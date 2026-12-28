export const GITHUB_URL = 'https://github.com/frontendmu?ref=frontend.mu'
export const DISCORD_URL = 'https://discord.gg/WxXW9Jvv6k?ref=frontend.mu'
export const WHATSAPP_URL = 'https://chat.whatsapp.com/CqXAj6m8NtQB6NN8B9aoEJ'
export const TWITTER_URL = 'https://twitter.com/frontendmu?ref=frontend.mu'
export const INSTAGRAM_URL = 'https://www.instagram.com/frontend.mu/?ref=frontend.mu'
export const LINKEDIN_URL = 'https://www.linkedin.com/company/frontendmu/?ref=frontend.mu'

// Values match models.Meals and models.ContactMethods on the server.
export const MEAL_CHOICES = [
  { value: 'veg', label: 'Veg' },
  { value: 'non_veg', label: 'Non-veg' },
  { value: 'no_food', label: 'No food' },
] as const

export type Meal = (typeof MEAL_CHOICES)[number]['value']

export type ContactMethod = 'email' | 'phone'

export function mealLabel(meal: string | null | undefined) {
  return MEAL_CHOICES.find((choice) => choice.value === meal)?.label ?? null
}
