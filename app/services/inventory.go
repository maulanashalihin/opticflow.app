package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type InventoryService struct {
	tenantDBMgr *TenantDBManager
}

func NewInventoryService(tenantDBMgr *TenantDBManager) *InventoryService {
	return &InventoryService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *InventoryService) getFrameRepo(tenantSlug string) (*repositories.FrameRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewFrameRepository(db), nil
}

func (s *InventoryService) getLensRepo(tenantSlug string) (*repositories.LensRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewLensRepository(db), nil
}

func (s *InventoryService) ListFrames(tenantSlug string, limit int, offset int) ([]models.FrameListItem, error) {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.ListFrames(limit, offset)
}

func (s *InventoryService) SearchFrames(tenantSlug string, query string) ([]models.FrameListItem, error) {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.SearchFrames(query, 50)
}

func (s *InventoryService) GetFrameByID(tenantSlug string, id int64) (*models.Frame, error) {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetFrameByID(id)
}

func (s *InventoryService) CreateFrame(tenantSlug string, req models.CreateFrameRequest) (*models.Frame, error) {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	frame := &models.Frame{
		Brand:  req.Brand,
		Model:  req.Model,
		Color:  req.Color,
		Price:  req.Price,
		Stock:  req.Stock,
		Images: req.Images,
	}

	if err := repo.CreateFrame(frame); err != nil {
		return nil, fmt.Errorf("failed to create frame: %w", err)
	}

	return frame, nil
}

func (s *InventoryService) UpdateFrame(tenantSlug string, id int64, req models.UpdateFrameRequest) (*models.Frame, error) {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	frame, err := repo.GetFrameByID(id)
	if err != nil {
		return nil, err
	}

	frame.Brand = req.Brand
	frame.Model = req.Model
	frame.Color = req.Color
	frame.Price = req.Price
	frame.Stock = req.Stock
	if req.Images != nil {
		frame.Images = req.Images
	}

	if err := repo.UpdateFrame(frame); err != nil {
		return nil, fmt.Errorf("failed to update frame: %w", err)
	}

	return frame, nil
}

func (s *InventoryService) DeleteFrame(tenantSlug string, id int64) error {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return err
	}
	return repo.DeleteFrame(id)
}

func (s *InventoryService) ListLenses(tenantSlug string, limit int, offset int) ([]models.LensListItem, error) {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.ListLenses(limit, offset)
}

func (s *InventoryService) SearchLenses(tenantSlug string, query string) ([]models.LensListItem, error) {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.SearchLenses(query, 50)
}

func (s *InventoryService) GetLensByID(tenantSlug string, id int64) (*models.Lens, error) {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetLensByID(id)
}

func (s *InventoryService) CreateLens(tenantSlug string, req models.CreateLensRequest) (*models.Lens, error) {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	lens := &models.Lens{
		Brand:     req.Brand,
		LensType:  req.LensType,
		BasePrice: req.BasePrice,
	}

	if err := repo.CreateLens(lens); err != nil {
		return nil, fmt.Errorf("failed to create lens: %w", err)
	}

	return lens, nil
}

func (s *InventoryService) UpdateLens(tenantSlug string, id int64, req models.UpdateLensRequest) (*models.Lens, error) {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	lens, err := repo.GetLensByID(id)
	if err != nil {
		return nil, err
	}

	lens.Brand = req.Brand
	lens.LensType = req.LensType
	lens.BasePrice = req.BasePrice

	if err := repo.UpdateLens(lens); err != nil {
		return nil, fmt.Errorf("failed to update lens: %w", err)
	}

	return lens, nil
}

func (s *InventoryService) DeleteLens(tenantSlug string, id int64) error {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return err
	}
	return repo.DeleteLens(id)
}

func (s *InventoryService) GetLensVariants(tenantSlug string, lensID int64) ([]models.LensVariant, error) {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetLensVariants(lensID)
}

func (s *InventoryService) UpdateLensVariants(tenantSlug string, lensID int64, variants []models.LensVariantDTO) ([]models.LensVariant, error) {
	repo, err := s.getLensRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	lensVariants := make([]models.LensVariant, len(variants))
	for i, v := range variants {
		lensVariants[i] = models.LensVariant{
			LensID: lensID,
			SPH:    v.SPH,
			CYL:    v.CYL,
			Stock:  v.Stock,
		}
	}

	if err := repo.ReplaceLensVariants(lensID, lensVariants); err != nil {
		return nil, fmt.Errorf("failed to update lens variants: %w", err)
	}

	return repo.GetLensVariants(lensID)
}

func (s *InventoryService) EnsureInventorySchema(tenantSlug string) error {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS frames (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		brand TEXT NOT NULL,
		model TEXT NOT NULL DEFAULT '',
		color TEXT NOT NULL DEFAULT '',
		price INTEGER NOT NULL DEFAULT 0,
		stock INTEGER NOT NULL DEFAULT 0,
		images TEXT DEFAULT '[]',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS lenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		brand TEXT NOT NULL,
		lens_type TEXT NOT NULL DEFAULT '',
		base_price INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS lens_variants (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		lens_id INTEGER NOT NULL,
		sph REAL NOT NULL DEFAULT 0,
		cyl REAL NOT NULL DEFAULT 0,
		stock INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (lens_id) REFERENCES lenses(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_lens_variants_lens ON lens_variants(lens_id);
	CREATE INDEX IF NOT EXISTS idx_lens_variants_sph_cyl ON lens_variants(lens_id, sph, cyl);
	`

	_, err = db.Exec(schema)
	return err
}

func (s *InventoryService) UploadFrameImage(tenantSlug string, frameID int64, fileData []byte, filename string, contentType string) (string, error) {
	allowedTypes := []string{"image/jpeg", "image/png", "image/gif", "image/webp"}
	isAllowed := false
	for _, allowed := range allowedTypes {
		if contentType == allowed {
			isAllowed = true
			break
		}
	}
	if !isAllowed {
		return "", fmt.Errorf("invalid file type: %s", contentType)
	}

	if len(fileData) > 5*1024*1024 {
		return "", fmt.Errorf("file too large: %d bytes", len(fileData))
	}

	frameDir := filepath.Join("storage", "frames", strconv.FormatInt(frameID, 10))
	if err := os.MkdirAll(frameDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	ext := filepath.Ext(filename)
	if ext == "" {
		switch contentType {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/gif":
			ext = ".gif"
		case "image/webp":
			ext = ".webp"
		default:
			ext = ".jpg"
		}
	}

	uniqueFilename := fmt.Sprintf("%d_%d%s", frameID, time.Now().UnixNano(), ext)
	uploadPath := filepath.Join(frameDir, uniqueFilename)

	if err := os.WriteFile(uploadPath, fileData, 0644); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	imageURL := filepath.ToSlash(filepath.Join("/storage/frames", strconv.FormatInt(frameID, 10), uniqueFilename))
	return imageURL, nil
}

func (s *InventoryService) AddFrameImage(tenantSlug string, frameID int64, imageURL string) error {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return err
	}

	frame, err := repo.GetFrameByID(frameID)
	if err != nil {
		return err
	}

	frame.Images = append(frame.Images, imageURL)

	return repo.UpdateFrame(frame)
}

func (s *InventoryService) RemoveFrameImage(tenantSlug string, frameID int64, imageURL string) error {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return err
	}

	frame, err := repo.GetFrameByID(frameID)
	if err != nil {
		return err
	}

	newImages := []string{}
	for _, img := range frame.Images {
		if img != imageURL {
			newImages = append(newImages, img)
		}
	}
	frame.Images = newImages

	return repo.UpdateFrame(frame)
}

func (s *InventoryService) ReorderFrameImages(tenantSlug string, frameID int64, imageOrder []string) error {
	repo, err := s.getFrameRepo(tenantSlug)
	if err != nil {
		return err
	}

	frame, err := repo.GetFrameByID(frameID)
	if err != nil {
		return err
	}

	frame.Images = imageOrder

	return repo.UpdateFrame(frame)
}

func (s *InventoryService) DeleteFrameImageFile(imageURL string) error {
	filePath := filepath.FromSlash(strings.TrimPrefix(imageURL, "/"))
	return os.Remove(filePath)
}
