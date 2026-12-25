;;; $DOOMDIR/config.el -*- lexical-binding: t; -*-

(setq user-full-name "sasha")

(setq doom-font (font-spec :family "MonaspiceKr Nerd Font Mono" :size 12)
      doom-variable-pitch-font (font-spec :family "MonaspiceKr Nerd Font Mono" :size 13))

(setq doom-theme 'doom-ayu-mirage)

(setq display-line-numbers-type t)

(setq org-directory "~/org/")

;; Terminal appearance fix for dark background
(defun apply-terminal-appearance (&optional frame)
  (let ((target (or frame (selected-frame))))
    (with-selected-frame target
      (unless (display-graphic-p target)
        (dolist (face '(default line-number line-number-current-line fringe))
          (when (facep face)
            (set-face-background face "unspecified-bg" target)))
        (when (facep 'vertical-border)
          (set-face-attribute 'vertical-border target
                              :background "unspecified-bg"
                              :foreground (or (face-foreground 'line-number nil t) "gray30")))))))

(add-hook 'window-setup-hook #'apply-terminal-appearance)
(add-hook 'after-make-frame-functions #'apply-terminal-appearance)
(apply-terminal-appearance)

;; Nerd icons
(setq nerd-icons-font-family "MonaspiceKr Nerd Font Mono"
      nerd-icons-color-icons t)
