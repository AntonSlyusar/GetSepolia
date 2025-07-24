package session

import (
	"GETSEPOLIA/internal/browser"
	"GETSEPOLIA/internal/captcha"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

func StartSession(ethAddress string, proxy string) error {
	ctx, cancel := browser.NewBrowserContext(proxy)
	defer cancel()

	for attempt := 1; attempt <= 3; attempt++ {

		if attempt == 1 {
			if err := browser.NavigateToURL(ctx, "https://sepolia-faucet.pk910.de/"); err != nil {
				log.Fatalf("Перехід на сторінку: %w", err)
				return err
			}
		} else {
			if err := browser.RefreshPage(ctx); err != nil {
				log.Fatalf("не вдалося оновити сторінку: %w", err)
				return err
			}
		}

		err := browser.EnterETHAddress(ctx, ethAddress)
		if err != nil {
			log.Fatalf("Не вдалося ввести адресу: %v", err)
			return err
		}

		//Solve CAPTCHA
		captchaType, err := browser.DetectCaptchaType(ctx)
		if err != nil {
			log.Printf("Не вдалося визначити тип капчі: %v", err)
			continue
		}
		if captchaType == browser.CaptchaTypeHCaptcha {
			captchaToken, _, err := captcha.SolveHCaptcha(proxy)
			if err != nil {
				log.Printf("Не вдалося вирішити капчу: %v", err)
				continue
			}

			err = browser.InjectCaptchaToken(ctx, captchaToken)
			if err != nil {
				log.Printf("Помилка вставки капча-токену: %v", err)
				continue
			}
		}
		if captchaType == browser.CaptchaTypeRecaptcha {
			captchaToken, err := captcha.SolveReCAPTCHA()
			if err != nil {
				log.Printf("Не вдалося вирішити капчу: %v", err)
				continue
			}
			err = chromedp.Run(ctx,
				chromedp.Evaluate(fmt.Sprintf(`document.querySelector('textarea[name="g-recaptcha-response"]').value = '%s'`, captchaToken), nil),
				chromedp.Evaluate(fmt.Sprintf(`document.getElementById('g-recaptcha-response').innerHTML = '%s'`, captchaToken), nil),
				chromedp.Sleep(2*time.Second),
			)
			if err != nil {
				log.Printf("Не вдалося вставити токен капчі: %v", err)
				continue
			}
		}

		err = browser.ClickStartMining(ctx)
		time.Sleep(3 * time.Second)
		if err != nil {
			log.Fatalf("Не вдалося натиснути кнопку Start Mining: %v", err)
			continue
		}

		invalideCaptcha, _ := browser.CheckForInvalidCaptchaError(ctx)
		if invalideCaptcha {
			log.Println("[INVALID_CAPTCHA] — повторюємо спробу...")
			continue
		}
		break
	}

	log.Println("Кнопку натиснуто. Очікуємо на відкриття вікна майнінгу...")
	time.Sleep(30 * time.Second)

	log.Println("[✓] Майнінг запущено. Починаємо моніторинг...")
	reward, err := browser.MonitorMiningSession(ctx)
	if err != nil {
		log.Fatalf("Помилка моніторингу: %v", err)
		return err
	}
	log.Printf("Адрес гаманця:%v Нагорода:%f", ethAddress, reward)

	err = browser.ClickStopMining(ctx)
	if err != nil {
		log.Fatalf("Не вдалося натиснути кнопку Stop Mining: %v", err)
		return err
	}
	time.Sleep(4 * time.Second)
	err = browser.ClickClaimRewards(ctx)
	if err != nil {
		log.Fatalf("Не вдалося натиснути кнопку Claim rewawrds: %v", err)
		return err
	}
	time.Sleep(10 * time.Second)
	return nil
}