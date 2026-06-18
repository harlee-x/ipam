package services

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type ScanProgress struct {
	SubnetID    uint      `json:"subnet_id"`
	Total       int       `json:"total"`
	Scanned     int       `json:"scanned"`
	Status      string    `json:"status"`
	OccupiedIPs []uint    `json:"occupied_ips"`
	Error       string    `json:"error,omitempty"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time,omitempty"`
}

type ScanProgressService struct {
	progress   map[uint]*ScanProgress
	mu         sync.RWMutex
	nextTaskID uint64
}

var scanProgressInstance *ScanProgressService
var scanProgressOnce sync.Once

func GetScanProgressService() *ScanProgressService {
	scanProgressOnce.Do(func() {
		scanProgressInstance = &ScanProgressService{
			progress:   make(map[uint]*ScanProgress),
			nextTaskID: 1,
		}
	})
	return scanProgressInstance
}

func (s *ScanProgressService) StartScan(subnetID uint, total int) uint {
	taskID := uint(atomic.AddUint64(&s.nextTaskID, 1))

	s.mu.Lock()
	defer s.mu.Unlock()

	s.progress[taskID] = &ScanProgress{
		SubnetID:  subnetID,
		Total:     total,
		Scanned:   0,
		Status:    "running",
		StartTime: time.Now(),
	}

	return taskID
}

func (s *ScanProgressService) UpdateProgress(taskID uint, scanned int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.progress[taskID]; ok {
		p.Scanned = scanned
	}
}

func (s *ScanProgressService) AddOccupiedIP(taskID uint, ipID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.progress[taskID]; ok {
		p.OccupiedIPs = append(p.OccupiedIPs, ipID)
	}
}

func (s *ScanProgressService) CompleteScan(taskID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.progress[taskID]; ok {
		p.Status = "completed"
		p.EndTime = time.Now()
		if p.Scanned < p.Total {
			p.Scanned = p.Total
		}
	}
}

func (s *ScanProgressService) FailScan(taskID uint, errMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.progress[taskID]; ok {
		p.Status = "failed"
		p.Error = errMsg
		p.EndTime = time.Now()
	}
}

func (s *ScanProgressService) GetProgress(taskID uint) (*ScanProgress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if p, ok := s.progress[taskID]; ok {
		// Return a copy to avoid data race with concurrent updates
		copy := *p
		return &copy, nil
	}
	return nil, fmt.Errorf("scan task not found")
}

func (s *ScanProgressService) GetProgressBySubnet(subnetID uint) *ScanProgress {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.progress {
		if p.SubnetID == subnetID && p.Status == "running" {
			copy := *p
			return &copy
		}
	}
	return nil
}

func (s *ScanProgressService) GetRunningProgressBySubnet(subnetID uint) *ScanProgress {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.progress {
		if p.SubnetID == subnetID && p.Status == "running" {
			copy := *p
			return &copy
		}
	}
	return nil
}

func (s *ScanProgressService) RemoveProgress(taskID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.progress, taskID)
}

func (s *ScanProgressService) GetProgressPercent(taskID uint) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if p, ok := s.progress[taskID]; ok {
		if p.Total == 0 {
			return 0, nil
		}
		return (p.Scanned * 100) / p.Total, nil
	}
	return 0, fmt.Errorf("scan task not found")
}

func (s *ScanProgressService) CleanupCompleted(subnetID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for taskID, p := range s.progress {
		if p.SubnetID == subnetID && p.Status != "running" {
			delete(s.progress, taskID)
		}
	}
}
