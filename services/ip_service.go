package services

import (
	"fmt"
	"ipam/models"
	"ipam/pkg/logging"
	"ipam/utils"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

const (
	DefaultScanConcurrency = 20
)

type IPScanTask struct {
	IP     models.IPAddress
	Result chan<- *models.IPAddress
}

type IPService struct {
	concurrency int
}

func NewIPService() *IPService {
	return &IPService{
		concurrency: DefaultScanConcurrency,
	}
}

func NewIPServiceWithConcurrency(concurrency int) *IPService {
	if concurrency <= 0 {
		concurrency = DefaultScanConcurrency
	}
	return &IPService{
		concurrency: concurrency,
	}
}

// GetAvailableIPs retrieves available and allocated IPs in a subnet
func (s *IPService) GetAvailableIPs(subnetID uint) ([]models.IPAddress, error) {
	var ips []models.IPAddress
	validStatuses := []string{string(models.IPStatusAvailable), string(models.IPStatusUsed)}
	err := models.DB.Preload("Subnet").Where("subnet_id = ? AND status IN ?", subnetID, validStatuses).Order("created_at ASC").Find(&ips).Error
	return ips, err
}

// GetIPsByStatus retrieves IPs in a subnet by status
func (s *IPService) GetIPsByStatus(subnetID uint, status string) ([]models.IPAddress, error) {
	var ips []models.IPAddress
	err := models.DB.Where("subnet_id = ? AND status = ?", subnetID, status).Find(&ips).Error
	return ips, err
}

// GetIPsBySubnet retrieves all IPs in a subnet
func (s *IPService) GetIPsBySubnet(subnetID uint) ([]models.IPAddress, error) {
	var ips []models.IPAddress
	err := models.DB.Where("subnet_id = ?", subnetID).Find(&ips).Error
	return ips, err
}

// GetIPByID retrieves an IP address by ID
func (s *IPService) GetIPByID(ipID uint) (*models.IPAddress, error) {
	var ip models.IPAddress
	err := models.DB.Preload("Subnet").First(&ip, ipID).Error
	if err != nil {
		return nil, err
	}
	return &ip, nil
}

// ScanSubnetForOccupiedIPs scans IPs in a subnet to detect occupied IPs
func (s *IPService) ScanSubnetForOccupiedIPs(subnetID uint) ([]models.IPAddress, error) {
	logging.Info("Starting subnet scan", zap.Uint("subnet_id", subnetID))

	var ips []models.IPAddress
	if err := models.DB.Where("subnet_id = ?", subnetID).Find(&ips).Error; err != nil {
		logging.Error("Failed to fetch IPs for subnet scan", zap.Uint("subnet_id", subnetID), zap.Error(err))
		return nil, err
	}

	now := time.Now()
	var occupiedIPs []models.IPAddress
	total := len(ips)
	scanned := 0

	logging.Debug("Subnet scan initialized", zap.Uint("subnet_id", subnetID), zap.Int("total_ips", total))

	for _, ip := range ips {
		if ip.Status == models.IPStatusAllocated || ip.Status == models.IPStatusManualLocked || ip.Status == models.IPStatusOccupied {
			scanned++
			continue
		}

		if utils.PingIP(ip.IP) {
			ip.Status = models.IPStatusUsed
			ip.LastScannedAt = &now
			if err := models.DB.Save(&ip).Error; err != nil {
				logging.Warn("Failed to update IP status", zap.String("ip", ip.IP), zap.Error(err))
			} else {
				occupiedIPs = append(occupiedIPs, ip)
				logging.Debug("IP marked as used", zap.String("ip", ip.IP))
			}
		} else {
			ip.Status = models.IPStatusAvailable
			ip.LastScannedAt = &now
			if err := models.DB.Save(&ip).Error; err != nil {
				logging.Warn("Failed to update IP status", zap.String("ip", ip.IP), zap.Error(err))
			}
		}
		scanned++
	}

	logging.Info("Subnet scan completed",
		zap.Uint("subnet_id", subnetID),
		zap.Int("scanned", scanned),
		zap.Int("occupied_found", len(occupiedIPs)))

	return occupiedIPs, nil
}

// ScanSubnetAsync scans IPs in a subnet with progress tracking and concurrency control
func (s *IPService) ScanSubnetAsync(subnetID uint, taskID uint) {
	logging.Info("Starting async subnet scan",
		zap.Uint("subnet_id", subnetID),
		zap.Uint("task_id", taskID),
		zap.Int("concurrency", s.concurrency))

	scanProgress := GetScanProgressService()
	defer scanProgress.CompleteScan(taskID)

	var ips []models.IPAddress
	if err := models.DB.Where("subnet_id = ?", subnetID).Find(&ips).Error; err != nil {
		logging.Error("Failed to fetch IPs for async scan", zap.Uint("subnet_id", subnetID), zap.Error(err))
		scanProgress.FailScan(taskID, err.Error())
		return
	}

	now := time.Now()
	total := len(ips)
	tasks := make(chan IPScanTask, total)
	results := make(chan *models.IPAddress, total)
	scanned := 0
	var mu sync.Mutex
	var dbMu sync.Mutex // 添加数据库操作互斥锁
	var wg sync.WaitGroup

	workerCount := s.concurrency
	if workerCount > total {
		workerCount = total
	}

	logging.Debug("Async scan worker pool initialized",
		zap.Uint("subnet_id", subnetID),
		zap.Int("workers", workerCount),
		zap.Int("total_ips", total))

	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range tasks {
				ip := task.IP
				var resultIP *models.IPAddress

				// 确保 IP 地址不包含子网掩码
				ipAddr := ip.IP
				if idx := strings.Index(ipAddr, "/"); idx != -1 {
					ipAddr = ipAddr[:idx]
				}

				logging.Debug("Worker scanning IP",
					zap.Int("worker_id", workerID),
					zap.Uint("ip_id", ip.ID),
					zap.String("ip", ipAddr))

				isAlive := utils.PingIP(ipAddr)

				logging.Debug("Ping result",
					zap.Int("worker_id", workerID),
					zap.String("ip", ipAddr),
					zap.Bool("is_alive", isAlive))

				dbMu.Lock()
				var newStatus models.IPStatus
				if isAlive {
					newStatus = models.IPStatusUsed
				} else {
					newStatus = models.IPStatusAvailable
				}

				err := models.DB.Model(&models.IPAddress{}).
					Where("id = ?", ip.ID).
					Updates(map[string]interface{}{
						"status":          newStatus,
						"last_scanned_at": now,
					}).Error

				if err != nil {
					logging.Warn("Failed to update IP status", zap.String("ip", ip.IP), zap.Error(err))
					resultIP = nil
				} else {
					if isAlive {
						logging.Debug("IP marked as used", zap.String("ip", ip.IP), zap.Uint("ip_id", ip.ID))
						resultIP = &ip
					} else {
						logging.Debug("IP marked as available", zap.String("ip", ip.IP), zap.Uint("ip_id", ip.ID))
						resultIP = nil
					}
				}
				dbMu.Unlock()

				task.Result <- resultIP

				mu.Lock()
				scanned++
				scanProgress.UpdateProgress(taskID, scanned)
				mu.Unlock()
			}
		}(w)
	}

	go func() {
		for i := range ips {
			ip := ips[i] // 创建局部副本，避免闭包引用问题
			if ip.Status == models.IPStatusAllocated || ip.Status == models.IPStatusManualLocked || ip.Status == models.IPStatusOccupied {
				mu.Lock()
				scanned++
				scanProgress.UpdateProgress(taskID, scanned)
				mu.Unlock()
				continue
			}
			tasks <- IPScanTask{IP: ip, Result: results}
		}
		close(tasks)
	}()

	var occupiedCount int32
	go func() {
		for result := range results {
			if result != nil {
				scanProgress.AddOccupiedIP(taskID, result.ID)
				atomic.AddInt32(&occupiedCount, 1)
			}
		}
	}()

	wg.Wait()
	close(results)

	logging.Info("Async subnet scan completed",
		zap.Uint("subnet_id", subnetID),
		zap.Uint("task_id", taskID),
		zap.Int("total_scanned", total),
		zap.Int32("occupied_found", atomic.LoadInt32(&occupiedCount)))
}

// ScanSingleIP scans a single IP address
func (s *IPService) ScanSingleIP(ipID uint) (*models.IPAddress, error) {
	var ip models.IPAddress
	if err := models.DB.First(&ip, ipID).Error; err != nil {
		return nil, err
	}

	if ip.Status == models.IPStatusAllocated || ip.Status == models.IPStatusManualLocked || ip.Status == models.IPStatusOccupied {
		return &ip, nil
	}

	now := time.Now()
	if utils.PingIP(ip.IP) {
		ip.Status = models.IPStatusUsed
	} else {
		ip.Status = models.IPStatusAvailable
	}
	ip.LastScannedAt = &now

	if err := models.DB.Save(&ip).Error; err != nil {
		return nil, err
	}

	return &ip, nil
}

// ManuallyLockIP manually locks an IP
func (s *IPService) ManuallyLockIP(ipID uint) error {
	var ip models.IPAddress
	if err := models.DB.First(&ip, ipID).Error; err != nil {
		return err
	}

	if ip.Status != models.IPStatusAvailable {
		return fmt.Errorf("IP %s is not available (current status: %s), cannot lock", ip.IP, ip.Status)
	}

	if err := models.DB.Model(&ip).Update("status", models.IPStatusManualLocked).Error; err != nil {
		return err
	}

	return nil
}

// UnlockIP unlocks a manually locked IP
func (s *IPService) UnlockIP(ipID uint) error {
	var ip models.IPAddress
	if err := models.DB.First(&ip, ipID).Error; err != nil {
		return err
	}

	if ip.Status != models.IPStatusManualLocked {
		return fmt.Errorf("IP %s is not manually locked (current status: %s), cannot unlock", ip.IP, ip.Status)
	}

	if err := models.DB.Model(&ip).Update("status", models.IPStatusAvailable).Error; err != nil {
		return err
	}

	return nil
}

// ReclaimIP reclaims an IP address
func (s *IPService) ReclaimIP(ipID uint) error {
	var ip models.IPAddress
	if err := models.DB.First(&ip, ipID).Error; err != nil {
		return err
	}

	if ip.Status != models.IPStatusAllocated {
		return fmt.Errorf("IP %s is not allocated (current status: %s), cannot reclaim", ip.IP, ip.Status)
	}

	if utils.PingIP(ip.IP) {
		return fmt.Errorf("IP %s is still alive, cannot reclaim", ip.IP)
	}

	if err := models.DB.Model(&ip).Update("status", models.IPStatusAvailable).Error; err != nil {
		return err
	}

	return nil
}

// AllocateIP allocates an IP address
func (s *IPService) AllocateIP(ipID uint) error {
	var ip models.IPAddress
	if err := models.DB.First(&ip, ipID).Error; err != nil {
		return err
	}

	if ip.Status != models.IPStatusAvailable && ip.Status != models.IPStatusUsed {
		return fmt.Errorf("IP %s is not available or used (current status: %s), cannot allocate", ip.IP, ip.Status)
	}

	if err := models.DB.Model(&ip).Update("status", models.IPStatusAllocated).Error; err != nil {
		return err
	}

	return nil
}
