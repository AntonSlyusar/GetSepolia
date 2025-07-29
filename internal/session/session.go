package session

import (
	"GETSEPOLIA/internal/browser"
	"GETSEPOLIA/internal/captcha"
	"fmt"
	"log"
	"log/slog"
	"time"

	"github.com/chromedp/chromedp"
)

func StartSession(ethAddress string, proxy string) error {
	ctx, cancel := browser.NewBrowserContext(proxy)
	defer cancel()

	for attempt := 1; attempt <= 3; attempt++ {

		if attempt == 1 {
			if err := browser.NavigateToURL(ctx, "https://sepolia-faucet.pk910.de/"); err != nil {
				slog.Error("Перехід на сторінку:", "error", err)
				return err
			}
		} else {
			if err := browser.RefreshPage(ctx); err != nil {
				slog.Error("не вдалося оновити сторінку:", "error", err)
				return err
			}
		}
		
		time.Sleep(4 * time.Second)
		err := browser.EnterETHAddress(ctx, ethAddress)
		if err != nil {
			slog.Error("Не вдалося ввести адресу:",  "error", err)
			return err
		}

		captchaType, err := browser.DetectCaptchaType(ctx)
		if err != nil {
			slog.Error("Не вдалося визначити тип капчі:", "error", err)
			continue
		}
		if captchaType == browser.CaptchaTypeHCaptcha {
			captchaToken, _, err := captcha.SolveHCaptcha(proxy)
			if err != nil {
				slog.Error("Не вдалося вирішити капчу:",  "error", err)
				continue
			}

			err = browser.InjectCaptchaToken(ctx, captchaToken)
			if err != nil {
				slog.Error("Помилка вставки капча-токену:",  "error", err)
				continue
			}
		}
		if captchaType == browser.CaptchaTypeRecaptcha {
			captchaToken, err := captcha.SolveReCAPTCHA()
			if err != nil {
				slog.Error("Не вдалося вирішити капчу:",  "error", err)
				continue
			}
			err = chromedp.Run(ctx,
				chromedp.Evaluate(fmt.Sprintf(`document.querySelector('textarea[name="g-recaptcha-response"]').value = '%s'`, captchaToken), nil),
				chromedp.Evaluate(fmt.Sprintf(`document.getElementById('g-recaptcha-response').innerHTML = '%s'`, captchaToken), nil),
				chromedp.Sleep(2*time.Second),
			)
			if err != nil {
				slog.Error("Не вдалося вставити токен капчі:",  "error", err)
				continue
			}
		}

		err = browser.ClickStartMining(ctx)
		time.Sleep(3 * time.Second)
		if err != nil {
			slog.Error("Не вдалося натиснути кнопку Start Mining:",  "error", err)
			continue
		}

		time.Sleep(3 * time.Second)
		invalideCaptcha, err := browser.CheckForInvalidCaptchaError(ctx)
		if invalideCaptcha && attempt == 3 {
			slog.Info("[INVALID_CAPTCHA] — після 3 спроб")
			return err
		}
		if invalideCaptcha {
			slog.Info("[INVALID_CAPTCHA] — повторюємо спробу...")
			continue
		}
		break
	}

	slog.Info("Кнопку натиснуто. Очікуємо на відкриття вікна майнінгу...")
	time.Sleep(30 * time.Second)

	slog.Info("[✓] Майнінг запущено. Починаємо моніторинг...")
	reward, err := browser.MonitorMiningSession(ctx)
	if err != nil {
		slog.Error("Помилка моніторингу:",  "error", err)
		log.Fatalf("Помилка моніторингу: %v", err)
		return err
	}
	slog.Info(fmt.Sprintf("Адрес гаманця:%v Нагорода:%f", ethAddress, reward))

	err = browser.ClickStopMining(ctx)
	if err != nil {
		slog.Error("Не вдалося натиснути кнопку Stop Mining:",  "error", err)
		return err
	}
	time.Sleep(4 * time.Second)
	err = browser.ClickClaimRewards(ctx)
	if err != nil {
		slog.Error("Не вдалося натиснути кнопку Claim rewawrds:",  "error", err)
		return err
	}
	time.Sleep(10 * time.Second)
	return nil
}