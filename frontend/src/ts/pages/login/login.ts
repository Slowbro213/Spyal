import { Importance, initToast, Level } from '@alspy/services/toast';
import { navigateToPage } from '@alspy/spa';
import { safeNext } from '@alspy/utils/safeNext';
import { errorMessage } from '@alspy/utils/errorMessage';
import type { LoginForm } from './types';
import { responseError, TurnstileWidget } from '@alspy/services/turnstile';

let captcha: TurnstileWidget | null = null;

async function handleFormSubmit(event: Event) {
  event.preventDefault();
  const toast = initToast();

  const { data } = (event as CustomEvent<{ data: Record<string, string> }>)
    .detail;

  const formData: LoginForm = {
    username: data.username?.trim() ?? '',
    password: data.password?.trim() ?? '',
  };

  if (!formData.username || !formData.password) {
    toast.show(Level.Error, Importance.Major, {
      message: 'Plotësoni të gjitha fushat!',
    });
    return;
  }

  try {
    const token = captcha?.token() ?? '';
    if (captcha?.configured() && !token) {
      toast.show(Level.Warning, Importance.Major, {
        message: 'Përfundo kontrollin e sigurisë para se të vazhdosh.',
      });
      return;
    }

    const body = new URLSearchParams();
    body.set('username', formData.username);
    body.set('password', formData.password);
    if (token) body.set('cf-turnstile-response', token);

    const submit = document.querySelector<HTMLButtonElement>(
      '#login-form button[type="submit"]'
    );
    if (submit) {
      submit.disabled = true;
      submit.querySelector('span')!.textContent = 'Duke hyrë…';
    }

    const res = await fetch('/login', {
      method: 'POST',
      body: body,
    });

    if (!res.ok) {
      throw new Error(
        await responseError(res, 'Nuk mundëm të të identifikonim.')
      );
    }

    const username = formData.username;

    document.dispatchEvent(
      new CustomEvent('auth:authenticated', {
        detail: { username },
        bubbles: true,
        composed: true,
      })
    );

    const next = safeNext(
      new URLSearchParams(window.location.search).get('next')
    );
    navigateToPage(next);
  } catch (err: unknown) {
    captcha?.reset();
    toast.show(Level.Error, Importance.Major, {
      message: errorMessage(err, 'Gabim në hyrje'),
    });
  } finally {
    const submit = document.querySelector<HTMLButtonElement>(
      '#login-form button[type="submit"]'
    );
    if (submit) {
      submit.disabled = false;
      submit.querySelector('span')!.textContent = 'Vazhdo';
    }
  }
}

function togglePassword() {
  const input = document.getElementById('password') as HTMLInputElement | null;
  const button = document.getElementById('toggle-password');
  if (!input || !button) return;

  const visible = input.type === 'text';
  input.type = visible ? 'password' : 'text';
  button.textContent = visible ? 'Shfaq' : 'Fshih';
  button.setAttribute(
    'aria-label',
    visible ? 'Shfaq fjalëkalimin' : 'Fshih fjalëkalimin'
  );
}

export const pageLoginInit = () => {
  document
    .getElementById('login-form')
    ?.addEventListener('smart-form:submit', handleFormSubmit);

  document
    .getElementById('toggle-password')
    ?.addEventListener('click', togglePassword);

  const target = document.getElementById('login-turnstile');
  if (target) {
    captcha = new TurnstileWidget(target);
    void captcha.render().catch(() => {
      initToast().show(Level.Error, Importance.Major, {
        message:
          'Kontrolli i sigurisë nuk u ngarkua. Provo të rifreskosh faqen.',
      });
    });
  }
};

export const pageLoginDestroy = () => {
  document
    .getElementById('login-form')
    ?.removeEventListener('smart-form:submit', handleFormSubmit);
  document
    .getElementById('toggle-password')
    ?.removeEventListener('click', togglePassword);
  captcha?.destroy();
  captcha = null;
};

export const pageLoginCache = () => 20_000_000;
