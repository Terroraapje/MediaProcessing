package processing

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"

	"github.com/nfnt/resize"
)

type Result struct {
	OutputPath string
}

type Processor struct {
	outputDir string
}

func NewProcessor(outputDir string) *Processor {
	return &Processor{outputDir: outputDir}
}

func (p *Processor) Process(inputPath string, jobID int64) (*Result, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	thumb := resize.Resize(300, 0, img, resize.Lanczos3)

	outputPath := filepath.Join(
		p.outputDir,
		fmt.Sprintf("%d.jpg", jobID),
	)

	out, err := os.Create(outputPath)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	if err := jpeg.Encode(out, thumb, nil); err != nil {
		return nil, err
	}

	return &Result{OutputPath: outputPath}, nil
}
