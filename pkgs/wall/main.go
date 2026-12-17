package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:          "wall",
		Short:        "Unsplash wallpapers with history",
		Version:      "0.1.0",
		SilenceUsage: true,
	}
	root.AddCommand(
		&cobra.Command{
			Use:     "next",
			Aliases: []string{"n"},
			Short:   "Show the next wallpaper, fetching a new one from Unsplash at the end of history",
			Args:    cobra.NoArgs,
			RunE:    func(cmd *cobra.Command, args []string) error { return next() },
		},
		&cobra.Command{
			Use:     "prev",
			Aliases: []string{"p"},
			Short:   "Go back to the previous wallpaper",
			Args:    cobra.NoArgs,
			RunE:    func(cmd *cobra.Command, args []string) error { return prev() },
		},
		&cobra.Command{
			Use:   "current",
			Short: "Re-apply the current wallpaper without fetching",
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, args []string) error { return current() },
		},
		&cobra.Command{
			Use:   "path",
			Short: "Print the current wallpaper path",
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, args []string) error { return currentPath() },
		},
		&cobra.Command{
			Use:     "save",
			Aliases: []string{"s"},
			Short:   "Copy the current wallpaper to ~/Pictures/wall",
			Args:    cobra.NoArgs,
			RunE:    func(cmd *cobra.Command, args []string) error { return save() },
		},
		collectionsCmd(),
		&cobra.Command{
			Use:     "key <access key>",
			Aliases: []string{"k"},
			Short:   "Store your Unsplash access key (unsplash.com/oauth/applications)",
			Args:    cobra.ExactArgs(1),
			RunE:    func(cmd *cobra.Command, args []string) error { return setKey(args) },
		},
	)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func collectionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "collections",
		Aliases: []string{"c"},
		Short:   "List, add or remove Unsplash collections to pick from (empty means any photo)",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:     "list",
			Aliases: []string{"l"},
			Short:   "List collection ids",
			Args:    cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				s, err := loadState()
				if err != nil {
					return err
				}
				if len(s.Collections) == 0 {
					fmt.Println("No collections: picking from all of Unsplash")
				} else {
					fmt.Println(strings.Join(s.Collections, "\n"))
				}
				return nil
			},
		},
		&cobra.Command{
			Use:     "add <id>",
			Aliases: []string{"a"},
			Short:   "Add a collection id, from unsplash.com/collections/<id>/...",
			Args:    cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if !collectionID.MatchString(args[0]) {
					return errors.New("Collection id must be letters, digits, _ or -, e.g. CWi_vYGTZU4")
				}
				s, err := loadState()
				if err != nil {
					return err
				}
				for _, id := range s.Collections {
					if id == args[0] {
						return nil
					}
				}
				s.Collections = append(s.Collections, args[0])
				return s.save()
			},
		},
		&cobra.Command{
			Use:     "remove <id>",
			Aliases: []string{"r"},
			Short:   "Remove a collection id",
			Args:    cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				s, err := loadState()
				if err != nil {
					return err
				}
				kept := s.Collections[:0]
				for _, id := range s.Collections {
					if id != args[0] {
						kept = append(kept, id)
					}
				}
				s.Collections = kept
				return s.save()
			},
		},
	)
	return cmd
}

func next() error {
	s, err := loadState()
	if err != nil {
		return err
	}
	photo := s.forward()
	if photo == nil {
		if s.Key == "" {
			return errors.New("No Unsplash key. Run: wall key <access key>")
		}
		fetched, err := fetchRandom(s.Key, s.Collections, screenWidth())
		if err != nil {
			return err
		}
		for _, old := range s.push(fetched) {
			_ = os.Remove(old.path())
		}
		photo = s.current()
	}
	if err := show(*photo); err != nil {
		return err
	}
	return s.save()
}

func prev() error {
	s, err := loadState()
	if err != nil {
		return err
	}
	photo := s.back()
	if photo == nil {
		return errors.New("No previous wallpaper")
	}
	if err := show(*photo); err != nil {
		return err
	}
	return s.save()
}

func currentPath() error {
	path, err := resolveWallpaperPath()
	if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func resolveWallpaperPath() (string, error) {
	s, err := loadState()
	if err != nil {
		return "", err
	}
	path := wallpaperPath(s, fallbackWallpaper())
	if path == "" {
		return "", errors.New("No wallpaper yet. Run: wall next")
	}
	return path, nil
}

func wallpaperPath(s *State, fallback string) string {
	if photo := s.current(); photo != nil {
		path := photo.path()
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return fallback
}

func current() error {
	s, err := loadState()
	if err != nil {
		return err
	}
	path := fallbackWallpaper()
	if photo := s.current(); photo != nil {
		path = photo.path()
	}
	if path == "" {
		return errors.New("No wallpaper yet. Run: wall next")
	}
	return apply(path, false)
}

func show(photo Photo) error {
	if err := apply(photo.path(), true); err != nil {
		return err
	}
	fmt.Printf("Photo by %s on Unsplash: %s\n", photo.Author, photo.Link)
	return nil
}

func save() error {
	s, err := loadState()
	if err != nil {
		return err
	}
	photo := s.current()
	if photo == nil {
		return errors.New("No wallpaper yet. Run: wall next")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, "Pictures", "wall")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	target := filepath.Join(dir, photo.ID+".jpg")
	if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
		if err := copyFile(photo.path(), target); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	fmt.Println(target)
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

var collectionID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func setKey(args []string) error {
	s, err := loadState()
	if err != nil {
		return err
	}
	s.Key = args[0]
	return s.save()
}
