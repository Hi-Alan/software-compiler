package main

import "path/filepath"

func (s *server) currentProject() projectInfo {
	s.mu.Lock()
	current := s.current
	s.mu.Unlock()
	if current == "" {
		current = s.defaultDir
	}
	info, err := inspectProject(current)
	if err != nil {
		return projectInfo{ID: filepath.Base(current), Name: filepath.Base(current), Dir: current, Status: "missing"}
	}
	return info
}

func (s *server) setCurrent(dir string) {
	s.mu.Lock()
	s.current = dir
	s.mu.Unlock()
}
