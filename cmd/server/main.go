package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/username/openclaw-lab-dashboard/internal/config"
	"github.com/username/openclaw-lab-dashboard/internal/database"
	"github.com/username/openclaw-lab-dashboard/internal/models"
	"github.com/username/openclaw-lab-dashboard/internal/runs"
	"github.com/username/openclaw-lab-dashboard/internal/skills"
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

	runRepo := runs.NewRepository(pool)
	skillRepo := skills.NewRepository(pool)

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		list, _ := runRepo.List(r.Context())
		skillsList, _ := skillRepo.List(r.Context())

		data := web.PageData{
			Title:        "OpenClaw Lab Dashboard",
			Summary:      runs.CalculateSummary(list),
			Runs:         list,
			SkillSummary: skills.CalculateSummary(skillsList),
			SkillReviews: skillsList,
		}

		web.Layout(data).Render(r.Context(), w)
	})

	// Test Runs handlers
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
			list, _ := runRepo.List(r.Context())
			skillsList, _ := skillRepo.List(r.Context())
			data := web.PageData{
				Summary:      runs.CalculateSummary(list),
				Runs:         list,
				SkillSummary: skills.CalculateSummary(skillsList),
				SkillReviews: skillsList,
				Error:        err.Error(),
			}
			web.DashboardContent(data).Render(r.Context(), w)
			return
		}

		runRepo.Create(r.Context(), run)

		list, _ := runRepo.List(r.Context())
		skillsList, _ := skillRepo.List(r.Context())
		data := web.PageData{
			Summary:      runs.CalculateSummary(list),
			Runs:         list,
			SkillSummary: skills.CalculateSummary(skillsList),
			SkillReviews: skillsList,
		}
		web.DashboardContent(data).Render(r.Context(), w)
	})

	mux.HandleFunc("DELETE /test-runs/{id}", func(w http.ResponseWriter, r *http.Request) {
		runRepo.Delete(r.Context(), r.PathValue("id"))
		list, _ := runRepo.List(r.Context())
		skillsList, _ := skillRepo.List(r.Context())
		data := web.PageData{
			Summary:      runs.CalculateSummary(list),
			Runs:         list,
			SkillSummary: skills.CalculateSummary(skillsList),
			SkillReviews: skillsList,
		}
		web.DashboardContent(data).Render(r.Context(), w)
	})

	// Skill Reviews handlers
	mux.HandleFunc("POST /skill-reviews", func(w http.ResponseWriter, r *http.Request) {
		purpose := r.FormValue("purpose")
		notes := r.FormValue("notes")

		rev := &models.SkillReview{
			SkillName:                r.FormValue("skill_name"),
			Source:                   r.FormValue("source"),
			Purpose:                  &purpose,
			RiskLevel:                r.FormValue("risk_level"),
			InstallDecision:          r.FormValue("install_decision"),
			HasRemoteScript:          r.FormValue("has_remote_script") == "on",
			AsksForSecrets:           r.FormValue("asks_for_secrets") == "on",
			BroadFilesystemAccess:    r.FormValue("broad_filesystem_access") == "on",
			SuspiciousInstallCommand: r.FormValue("suspicious_install_command") == "on",
			UnknownDependency:        r.FormValue("unknown_dependency") == "on",
			CredentialAccessRisk:     r.FormValue("credential_access_risk") == "on",
			Notes:                    &notes,
		}

		if err := skills.ValidateSkillReview(rev); err != nil {
			list, _ := runRepo.List(r.Context())
			skillsList, _ := skillRepo.List(r.Context())
			data := web.PageData{
				Summary:      runs.CalculateSummary(list),
				Runs:         list,
				SkillSummary: skills.CalculateSummary(skillsList),
				SkillReviews: skillsList,
				Error:        err.Error(),
			}
			web.DashboardContent(data).Render(r.Context(), w)
			return
		}

		skillRepo.Create(r.Context(), rev)

		list, _ := runRepo.List(r.Context())
		skillsList, _ := skillRepo.List(r.Context())
		data := web.PageData{
			Summary:      runs.CalculateSummary(list),
			Runs:         list,
			SkillSummary: skills.CalculateSummary(skillsList),
			SkillReviews: skillsList,
		}
		web.DashboardContent(data).Render(r.Context(), w)
	})

	mux.HandleFunc("DELETE /skill-reviews/{id}", func(w http.ResponseWriter, r *http.Request) {
		skillRepo.Delete(r.Context(), r.PathValue("id"))
		list, _ := runRepo.List(r.Context())
		skillsList, _ := skillRepo.List(r.Context())
		data := web.PageData{
			Summary:      runs.CalculateSummary(list),
			Runs:         list,
			SkillSummary: skills.CalculateSummary(skillsList),
			SkillReviews: skillsList,
		}
		web.DashboardContent(data).Render(r.Context(), w)
	})

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: mux,
	}

	log.Printf("Server starting on port %s", cfg.AppPort)
	go srv.ListenAndServe()

	<-ctx.Done()
	log.Println("Server shutting down...")
	srv.Shutdown(context.Background())
}
