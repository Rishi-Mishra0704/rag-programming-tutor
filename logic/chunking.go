package logic

import "strings"

func MakeChunks(fileContent string) []string {
	lines := strings.Split(fileContent, "\n")

	var chunks []string
	var current []string // lines for the current chunk

	for _, line := range lines {
		// hit a heading — save what we have, start new chunk
		if strings.HasPrefix(line, "#") {
			if len(current) > 0 {
				chunk := strings.TrimSpace(strings.Join(current, "\n"))
				if chunk != "" {
					chunks = append(chunks, chunk)
				}
			}
			current = []string{line} // start new chunk with this heading
		} else {
			current = append(current, line)
		}
	}

	// don't forget the last chunk
	if len(current) > 0 {
		chunk := strings.TrimSpace(strings.Join(current, "\n"))
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
	}

	return chunks
}
