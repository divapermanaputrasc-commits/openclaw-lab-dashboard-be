package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/username/openclaw-lab-dashboard/internal/config"
	"github.com/username/openclaw-lab-dashboard/internal/database"
	"github.com/username/openclaw-lab-dashboard/internal/models"
	"github.com/username/openclaw-lab-dashboard/internal/runs"
	web "github.com/username/openclaw-lab-dashboard/web/templates"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	repo := runs.NewRepository(pool)

	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// Dashboard
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		list, err := repo.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := web.PageData{
			Title:   "OpenClaw Lab Dashboard",
			Summary: runs.CalculateSummary(list),
			Runs:    list,
		}

		web.Layout(data).Render(r.Context(), w)
	})

	// Add test run
	mux.HandleFunc("POST /test-runs", func(w http.ResponseWriter, r *http.Request) {
		before, _ := strconv.Atoi(r.FormValue("before_tokens"))
		after, _ := strconv.Atoi(r.FormValue("after_tokens"))

		run := &models.TestRun{
			Provider:     r.FormValue("provider"),
			Model:        r.FormValue("model"),
			TestName:     r.FormValue("test_name"),
			TaskType:     r.FormValue("task_type"),
			BeforeTokens: before,
			AfterTokens:  after,
			Status:       models.TestRunStatus(r.FormValue("status")),
		}

		if err := runs.ValidateTestRun(run); err != nil {
			// Re-render dashboard with error
			list, _ := repo.List(r.Context())
			data := web.PageData{
				Title:   "OpenClaw Lab Dashboard",
				Summary: runs.CalculateSummary(list),
				Runs:    list,
				Error:   err.Error(),
			}
			web.DashboardContent(data).Render(r.Context(), w)
			return
		}

		if err := repo.Create(r.Context(), run); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Re-render dashboard content
		list, _ := repo.List(r.Context())
		data := web.PageData{
			Summary: runs.CalculateSummary(list),
			Runs:    list,
		}
		web.DashboardContent(data).Render(r.Context(), w)
	})

	// Delete test run
	mux.HandleFunc("DELETE /test-runs/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := repo.Delete(r.Context(), id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Re-render dashboard content
		list, _ := repo.List(r.Context())
		data := web.PageData{
			Summary: runs.CalculateSummary(list),
			Runs:    list,
		}
		web.DashboardContent(data).Render(r.Context(), w)
	})

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: mux,
	}

	go func() {
		log.Printf("Server starting on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	<-ctx.Done()
	log.Println("Server shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
