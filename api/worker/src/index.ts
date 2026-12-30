import { Container, getRandom } from "@cloudflare/containers";

// Keep at or below max_instances in wrangler.jsonc.
const INSTANCES = 1;

type EnvWithOptionalSecrets = Env & {
  SLACK_BOT_TOKEN?: string;
  GOOGLE_DRIVE_CREDENTIALS_JSON?: string;
};

export class ApiContainer extends Container<EnvWithOptionalSecrets> {
  defaultPort = 8080;
  sleepAfter = "15m";

  constructor(ctx: DurableObjectState<{}>, env: EnvWithOptionalSecrets) {
    super(ctx, env);
    this.envVars = {
      PORT: String(this.defaultPort),
      APP_ENV: env.APP_ENV,
      DATABASE_URL: env.DATABASE_URL,
      SUPABASE_URL: env.SUPABASE_URL,
      SUPABASE_PUBLISHABLE_KEY: env.SUPABASE_PUBLISHABLE_KEY,
      PORTAL_API_URL: env.PORTAL_API_URL,
      PORTAL_URL: env.PORTAL_URL,
      ALWAYS_ADMIN_EMAILS: env.ALWAYS_ADMIN_EMAILS,
      MEMBER_PORTAL_URL: env.MEMBER_PORTAL_URL,
      SLACK_FINANCE_CHANNEL_ID: env.SLACK_FINANCE_CHANNEL_ID,
      SLACK_BOT_TOKEN: env.SLACK_BOT_TOKEN ?? "",
      GOOGLE_DRIVE_RECEIPTS_FOLDER_ID: env.GOOGLE_DRIVE_RECEIPTS_FOLDER_ID,
      GOOGLE_DRIVE_CREDENTIALS_JSON: env.GOOGLE_DRIVE_CREDENTIALS_JSON ?? "",
    };
  }
}

export default {
  async fetch(request, env): Promise<Response> {
    const container = await getRandom(env.API_CONTAINER, INSTANCES);
    return container.fetch(request);
  },
} satisfies ExportedHandler<Env>;
