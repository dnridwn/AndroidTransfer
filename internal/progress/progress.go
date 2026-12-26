package progress

import "sync"

type Progress struct {
	totalSize      uint64
	sent           uint64
	current        uint64
	totalFiles     uint64
	processedFiles uint64
	onUpdate       func(totalFiles, processedFiles, totalSize, sent uint64)
	mu             sync.Mutex
}

func NewProgress(onUpdate func(totalFiles, processedFiles, totalSize, sent uint64)) *Progress {
	return &Progress{
		onUpdate: onUpdate,
	}
}

func (p *Progress) SetTotal(totalFiles, totalSize uint64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.totalFiles = totalFiles
	p.totalSize = totalSize
}

func (p *Progress) Update(sent uint64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.processedFiles >= p.totalFiles {
		return
	}

	p.current = sent
	if p.onUpdate != nil {
		p.onUpdate(p.totalFiles, p.processedFiles, p.totalSize, p.sent+p.current)
	}
}

func (p *Progress) Finish() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.sent += p.current
	p.current = 0
	p.processedFiles += 1
	if p.onUpdate != nil {
		p.onUpdate(p.totalFiles, p.processedFiles, p.totalSize, p.sent)
	}
}
