package insertmd

import (
	"errors"
	"strings"

	"github.com/ekalinin/github-markdown-toc.go/v2/internal/core/entity"
)

var (
	ErrMarkersNotFound     = errors.New("no <!--ts--> / <!--te--> markers found")
	ErrMultipleMarkerPairs = errors.New("multiple <!--ts--> / <!--te--> marker pairs found")
	ErrMarkersOutOfOrder   = errors.New("the <!--te--> marker precedes <!--ts-->")
)

// replaceBetweenMarkers writes the block using the opening marker's line ending
// and preserves the markers and surrounding content byte for byte.
func replaceBetweenMarkers(content, block []byte) ([]byte, error) {
	lines := strings.Split(string(content), "\n")

	startIdx, endIdx := -1, -1
	starts, ends := 0, 0
	for i, line := range lines {
		switch strings.TrimSpace(line) {
		case entity.MarkerStart:
			starts++
			if startIdx < 0 {
				startIdx = i
			}
		case entity.MarkerEnd:
			ends++
			if endIdx < 0 {
				endIdx = i
			}
		}
	}

	switch {
	case starts == 0 || ends == 0:
		return nil, ErrMarkersNotFound
	case starts > 1 || ends > 1:
		return nil, ErrMultipleMarkerPairs
	case endIdx < startIdx:
		return nil, ErrMarkersOutOfOrder
	}

	result := make([]string, 0, len(lines))
	result = append(result, lines[:startIdx+1]...)
	if len(block) > 0 {
		crlf := strings.HasSuffix(lines[startIdx], "\r")
		for line := range strings.SplitSeq(string(block), "\n") {
			if crlf && !strings.HasSuffix(line, "\r") {
				line += "\r"
			}
			result = append(result, line)
		}
	}
	result = append(result, lines[endIdx:]...)
	return []byte(strings.Join(result, "\n")), nil
}
