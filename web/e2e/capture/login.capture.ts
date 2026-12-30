import { expect, test } from './flow';

const EMAIL = 'player@example.com';
const PASSWORD = 'correct-horse';

const refusal = (status: number, code: string, message: string) => ({
  status,
  json: { error: { code, message } },
});

test('a player signs in, after every way of being refused', async ({ page, step }) => {
  await page.route('**/auth/refresh', (route) =>
    route.fulfill(refusal(401, 'UNAUTHORIZED', 'no cookie')),
  );
  await page.route('**/auth/login', (route) => {
    const { email, password } = route.request().postDataJSON() as Record<string, string>;
    if (email.trim() === '') {
      return route.fulfill(refusal(400, 'INVALID_REQUEST', 'email is invalid'));
    }
    if (password === '') {
      return route.fulfill(refusal(400, 'INVALID_REQUEST', 'password is too short'));
    }
    if (email !== EMAIL || password !== PASSWORD) {
      return route.fulfill(refusal(401, 'UNAUTHORIZED', 'invalid credentials'));
    }
    return route.fulfill({
      json: { data: { access_token: 'e2e-access-token', token_type: 'Bearer', expires_in: 900 } },
    });
  });
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [] } }));
  await page.route(/\/sheets\/owned\?kind=/, (route) => route.fulfill({ json: { data: [] } }));

  const attempt = async (email: string, password: string) => {
    await page.goto('/sign-in');
    await page.getByLabel('Email').fill(email);
    await page.getByLabel('Password', { exact: true }).fill(password);
    await page.getByRole('button', { name: 'Sign in' }).click();
  };
  const refused = async (name: string, email: string, password: string) => {
    await attempt(email, password);
    await expect(page.getByRole('alert')).toBeVisible();
    await step(name);
  };

  await refused('Wrong password', EMAIL, 'wrong-password');
  await refused('Wrong email', 'other@example.com', PASSWORD);
  await refused('Both empty', '', '');
  await refused('Empty email', '', PASSWORD);
  await refused('Empty password', EMAIL, '');

  await attempt(EMAIL, PASSWORD);
  await expect(page.getByTestId('sheets-screen')).toBeVisible();
  await step('Signed in');
});
