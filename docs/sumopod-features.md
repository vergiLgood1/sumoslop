# Sumopod platform features

Research snapshot: 2026-12-17. Sources are official Sumopod properties only:
`sumopod.com`, `docs.sumopod.com`, `api-services-docs.sumopod.com`,
`status.sumopod.com`, and the JavaScript bundles served by `sumopod.com`.

Labels used below:

- **Documented**: stated on an official docs page.
- **Observed**: present in official site or dashboard code, with no matching docs page.
- **Not found in official docs**: no official source confirmed it.

Prices, stock, model lists, and exchange rates are dynamic. The values below are
examples or snapshots, not guaranteed live pricing.

## Sources and site structure

| Surface | URL | Notes |
| --- | --- | --- |
| Marketing site | `https://sumopod.com` | Product landing pages, login, signup, dashboard SPA |
| Documentation | `https://docs.sumopod.com` | Redirects to `/introduction`; 89 English Markdown pages; append `.md` to any path |
| API Services docs | `https://api-services-docs.sumopod.com/` | Scalar reference for the separate API Services product |
| API Services OpenAPI | `https://api-services-docs.sumopod.com/openapi.json` | OpenAPI 3.1.0, title `API Services`, version `v1` |
| Status page | `https://status.sumopod.com/` | Better Stack page; reported Dashboard Operational on snapshot date |
| General API spec | `https://docs.sumopod.com/api` | Renders a generic Swagger Petstore placeholder, not a Sumopod platform API spec |
| Console entry | `https://console.sumopod.com` | Redirects to `/login` |

Docs navigation groups:

| Group | Pages |
| --- | --- |
| Getting Started | `introduction` |
| Guides: AI | Create API key, OpenAI-compatible API, use AI in app, change model, top up AI balance |
| Guides: API Service | External link to `api-services-docs.sumopod.com` |
| Guides: Billing | Top up billing |
| Guides: Chat | Use Chat |
| Guides: Cloud Payment | Create Cloud Payment, transactions |
| Guides: Database | Dedicated, shared, monitor, backups, settings |
| Guides: Domain | Buy, use, DNS, change nameserver |
| Guides: Managed Payment | Create, integrate, withdraw, settings, go live |
| Guides: Object Storage | Create, access, browse, settings |
| Guides: SMTP | Create, configure, custom domain, use custom domain, avoid spam, monitor |
| Guides: Services / Apps | n8n, n8n with AI, Hermes, QwenPaw, restart, reset password, monitor, logs, upgrade/renew, custom domain, file manager, configure |
| Guides: Support | Contact support |
| Guides: VPS | Buy, SSH, web console, upgrade, restart, reinstall/reset, change OS, reset password, firewall, bandwidth, renew/auto-renew, configuration, delete |
| Guides: VPS NAT | Buy, SSH, ports, domains, restart, reset password, reset, configuration, renew |
| Troubleshoot | Account, AI blocked, billing top-up, Object Storage CORS, Hermes, n8n, SMTP, VPS firewall/OS firewall/resource overload/SSH/username/provisioning |

Observed dashboard route groups under `sumopod.com/dashboard`:

- `vps`, `vps/create`, `vps/:id/{logs,snapshots,addon-disk}`, `vps-nat`
- `services`, `services/create`
- `database`, `database/create`, `database-dedicated`
- `storage`, `storage/create`
- `domain`
- `email`, `email-inbox`
- `ai`, `ai/{models,keys,quickstart,usage,transactions,subscription}`, `chat`
- `managed-payment`, `managed-payment/{businesses,face-verification,kyc-form,payments,settings,webhooks,withdrawals}`
- `cloud-payments`
- `api-services`, `api-services/{keys,quickstart,services,test,usage,settings}`
- `security`, `learn`, `pods`, `pods/create`, `billing`, `billing/payments`, `settings`, `support`, `social`

## Product catalog

| Product | Dashboard path | What it is | Docs status |
| --- | --- | --- | --- |
| VPS | `/dashboard/vps` | KVM VPS with public IP, Tencent provider | Documented |
| VPS NAT | `/dashboard/vps-nat` | KVM VPS without public IP, shared NAT hostname and port mappings | Documented |
| Apps (Services) | `/dashboard/services` | Managed app marketplace templates with plans, domains, logs, file manager | Documented |
| Shared Database | `/dashboard/database` | Shared server database billed per GB storage | Documented |
| Dedicated Database | `/dashboard/database-dedicated` | Reserved vCPU/RAM PostgreSQL instance | Documented |
| Object Storage | `/dashboard/storage` | S3-compatible bucket storage | Documented |
| Domains | `/dashboard/domain` | Domain registration and DNS management | Documented |
| Email SMTP | `/dashboard/email` | Transactional SMTP with email credits and custom domains | Documented |
| Email Inbox | `/dashboard/email-inbox` | Inbox route in dashboard navigation | Observed only |
| Sumopod AI | `/dashboard/ai` | OpenAI-compatible AI API, keys, models, usage, balance | Documented |
| Chat | `/dashboard/chat` | Built-in text chat using AI Balance | Documented |
| Managed Payment | `/dashboard/managed-payment` | Sumopod payment gateway for merchants, sandbox and live | Documented |
| Cloud Payments | `/dashboard/cloud-payments` | Top up third-party cloud provider accounts using IDR methods | Documented |
| API Services | `/dashboard/api-services` | Indonesian public data REST APIs with subscriptions and keys | Documented in separate API Services docs |
| Security Advisor | `/dashboard/security` | Resource security checks and website URL scans | Observed only |
| Learn | `/dashboard/learn` | Courses, videos, webinars routes | Observed only |
| Pods | `/dashboard/pods` | Pod list/create/detail routes | Observed only; frontend uses sample `dummyPods` data |
| Support | `/dashboard/support` | Support tickets with categories, urgency, attachments | Documented |
| Billing | `/dashboard/billing` | Sumopod Credit wallet, top-up, payments, vouchers | Documented |
| Settings | `/dashboard/settings` | Profile and customer billing details | Observed only |

## VPS

| Area | Details |
| --- | --- |
| Provider | Tencent only |
| Regions | Jakarta, Singapore, Johor Bahru, Bangkok, Hong Kong, Tokyo, Seoul, Virginia, Silicon Valley, Frankfurt, Sao Paulo |
| OS images | Linux distributions including Ubuntu Server 24.04 LTS, app images Hermes, OpenClaw, aaPanel, and Windows Server 2012 R2 to 2022 |
| Billing | Monthly, cancellable |
| Root password | Chosen at purchase, 12 to 30 characters, at least 3 of lowercase, uppercase, digits, symbols; allowed symbols are `` ()`~!@#$%^&*-+=_ ``; not stored by Sumopod |
| Plan pricing | Discounted at purchase; original price shown; upgrade uses normal price with prorated charge |
| Egress | Quota plans have hard monthly cap; example 512 GB at 20 Mbps. Hitting the cap shuts down the VPS until reset next month or upgrade. Unlimited plans marked infinity at 200 Mbps |
| Upgrade | Larger plans only, prorated, no downgrade |
| Delete | Only after subscription ends and VPS is suspended; data is deleted permanently |
| Restart | Reboot without deleting data; usually 5 to 10 minutes |
| Access | SSH, public and private IP, Web Console; username `ubuntu` for Tencent Ubuntu per troubleshooting page |
| Firewall | Default Allow All rule, all protocols, all ports, source `0.0.0.0/0`; add rules with application type, protocol, port or range, source CIDR, description |
| Usage tab | Bandwidth used, limit, remaining, percentage |
| Renew tab | Renew Now adds one month; Auto Renewal runs 3 days before expiry and charges default payment method, with email notification |
| Configuration tab | Rename VPS (minimum 3 characters), view specs and system info, Change OS, Reset VPS, Delete VPS |
| Reset VPS | Requires typing confirmation text `confirm reset`; wipes files, databases, config, software |
| Change OS | Confirmation text `change os`; cannot cross Windows and Linux per observed dialog copy |

Observed routes not in docs navigation: VPS logs, snapshots, addon disk.

## VPS NAT

| Area | Details |
| --- | --- |
| Network | KVM, no dedicated public IP, shared NAT hostname and assigned port mappings |
| Hostname | Up to 32 characters, lowercase letters, digits, hyphens |
| Root password | At least 8 characters with letters and digits; reset requires 8 to 64 characters, no spaces |
| Regions | Jakarta and Europe; Singapore listed as coming soon |
| OS | Ubuntu 24.04 LTS only; no Change OS option |
| Plans | 1 vCPU / 1 GB / 10 GB SSD up to 4 vCPU / 8 GB / 25 GB SSD |
| Price | Rp 20.000 to Rp 120.000/month in Jakarta; Rp 10.000 to Rp 60.000/month in Europe; stock varies |
| Network capacity | Shared 1 Gbps uplink, unlimited egress |
| Billing | Monthly from wallet balance |
| Upgrade | None; specs fixed for server lifetime |
| Ports tab | TCP only, UDP coming soon; assigned public port is automatic; choose destination port inside VPS; one SSH mapping to port 22 is required; quota shown; mappings survive reset; support can add ports beyond quota |
| Domains tab | Free subdomain under NAT hostname, 3 to 40 chars, for example `my-app.vps-eu1.sumopod.my.id`; or custom domain with two CNAME records, one validation; HTTPS managed by Sumopod; app serves plain HTTP on `0.0.0.0`; set Cloudflare records to DNS only; root domain needs CNAME flattening; limit shown, for example `3/10 domains` |
| Configuration tab | Rename 3 to 32 characters; rename changes display name only; view specs and system info |
| Reset | Wipes disk and reinstalls same OS; allowed once per day; hostname, domains, ports, plan, expiry unchanged; services must be restarted |
| Renew tab | Renew Now adds one month; renewal charged from wallet; Auto Renewal toggle is saved but not active yet |
| Outbound restrictions | Docs list blocked outbound ports including `tcp/25` and `tcp/23`; see VPS NAT troubleshooting and configuration |

## Apps (Services)

Marketplace templates documented: `n8n`, `n8n (ffmpeg included)`, `Hermes` by Nous Research, and `QwenPaw by Sumopod`.

| Area | Details |
| --- | --- |
| Create flow | Choose template, App Name, Region, plan tier, billing cycle; Deploy App |
| n8n tiers | Examples: 0.5C0.5G small tasks only, 1C1G minimum for chatbot or AI agent, 2C2G and up for heavier automations |
| Pricing examples | Hermes starts from Rp 10.000/month; QwenPaw starts from Rp 45.000/month; n8n prices and stock vary by tier |
| Access tab | Service URL and Admin Console credentials; Hermes provides username and password directly |
| Configuration | Docker Image with Edit Version, Environment Variables `KEY=VALUE`, Save and Deploy, Recent Deployments with status and duration, Auto Renewal |
| Advanced image behavior | Market templates only; docs show Edit Version on an existing image, not arbitrary Docker image plus registry deployment |
| Save and Deploy | Saving environment variables restarts the app automatically with short interruption |
| Restart | Restarts container without deleting data; no confirmation dialog; keeps Access URL and credentials |
| Reset Password | For dashboard-managed password apps such as n8n; Hermes and QwenPaw can change password in Configuration |
| Monitor tab | CPU Usage, Memory, Storage Used, Network inbound and outbound, Refresh |
| Logs tab | Live log stream with Refresh Logs |
| File Manager tab | Browse app filesystem, New File, New Folder, Download, Refresh |
| Custom Domain | Plain A record from domain DNS to Sumopod server IP, example `103.139.244.167`; propagation up to 24 to 48 hours |
| Upgrade and Renew | Renew extends current plan; available upgrades are larger tiers with prorated cost; no downgrade |
| Reset password CLI | n8n reset uses UI or CLI command `n8n user-management:reset`; n8n with ffmpeg uses CLI only |
| Delete | Frontend feature flag `VITE_APP_SERVICE_DELETE_FEATURE` is `true` |

Sumopod AI can be used as a model provider inside n8n by setting the Sumopod AI base URL and API key in an n8n AI credential.

## Databases

### Shared Database

| Area | Details |
| --- | --- |
| Type | Database on shared server, billed per GB of storage |
| Engines | PostgreSQL 16, MySQL 8, MariaDB 11, MS SQL Express 2025 at Rp 10.000/GB/month |
| Extensions | PostgreSQL 16 + PostGIS or + pgvector at Rp 12.500/GB/month; PostgreSQL 16 + PostGIS + pgvector at Rp 15.000/GB/month |
| Storage slider | 1 to 20 GB |
| Connection methods | Transaction Pooler, Session Pooler, Direct Connection per shared connection guide |
| Monitor tab | Active Connections against plan limit, Database Size, Cache Hit Ratio, Query Performance for slowest, most time, most called queries with call count, total/average time, rows returned; Live status and Refresh |
| Backups tab | Automatic daily backups; list of last 7 days with date, size, status; Download; no manual backup action |
| Settings tab | Auto Renewal, Renew Database adds 1 month, Rotate Password invalidates old password immediately |
| Feature flags observed | `VITE_DATABASE_BACKUP_FEATURE`, `VITE_DATABASE_DELETE_FEATURE`, `VITE_DATABASE_IP_ALLOWLIST_FEATURE`, `VITE_DATABASE_MONITOR_FEATURE`, `VITE_DATABASE_POOLER`, `VITE_DATABASE_RESET_PASSWORD_FEATURE` are `true` |

### Dedicated Database

| Area | Details |
| --- | --- |
| Type | Reserved vCPU and RAM on own instance |
| Engines | PostgreSQL only; currently PostgreSQL 17; MySQL, MariaDB, Redis marked Coming Soon |
| Flavors | 1 vCPU / 1 GB Rp 30.000/month; 1 vCPU / 2 GB Rp 45.000/month; 2 vCPU / 2 GB Rp 55.000/month; larger 2 vCPU / 4 GB, 2 vCPU / 8 GB, 4 vCPU / 8 GB may show Out of Stock |
| Storage | Billed separately, example Rp 5.000/GB/month; maximum depends on flavor |
| Billing | Flavor price plus storage price per month |
| Logs and web console | Frontend feature flags `VITE_DEDICATED_DATABASE_LOGS_FEATURE`, `VITE_DEDICATED_DATABASE_FILE_MANAGER_FEATURE`, `VITE_DEDICATED_DATABASE_WEB_CONSOLE_FEATURE` are `false` on snapshot |

## Object Storage

| Area | Details |
| --- | --- |
| Type | S3-compatible bucket |
| Provider and region | Provider plus region selection; example Cloudeka endpoint `https://kencana.basic.box.cloudeka.id`, region `kencana` |
| Naming | Globally unique bucket name following S3 rules |
| Size and price | 10 GB at Rp 6.500/month up to 2 TB at Rp 1.300.000/month |
| Quick Start tab | S3 Endpoint, Region, Bucket, Node.js AWS SDK, Python boto3, cURL examples, multipart upload support |
| Credentials tab | Access Key ID, Secret Access Key, Rotate Access Keys |
| File Browser tab | Upload, create folder, rename, delete, download, refresh |
| Usage tab | Storage used against plan limit |
| Settings tab | Auto Renewal, Billing and Renewal, manual renew |
| CORS | Not self-service; troubleshooting page directs users to support ticket |

## Domains

| Area | Details |
| --- | --- |
| Registration | Search name, select available TLD with live price, Register, complete payment |
| Default nameservers | `ns1.sumopod.com` and `ns2.sumopod.com` |
| DNS management | Record types A, AAAA, CNAME, MX, TXT, NS, DNAME; Select VPS shortcut fills record value; propagation up to 48 hours |
| CNAME note | Docs state CNAME records can only be managed through Cloudflare, requiring nameservers moved to Cloudflare |
| Nameserver tab | Update nameservers to use Sumopod DNS or external DNS |
| Observed routes | Child nameservers, transfer, domain settings routes exist in dashboard bundle |

## Email SMTP

| Area | Details |
| --- | --- |
| Activation | Included with account, no purchase or activation |
| Billing | Separate Email Credit Balance, counted per email sent |
| Credentials | Create multiple labeled credentials, delete independently; username and password shown |
| Connection | Host `smtp.sumopod.com`, port `465`, SSL/TLS enabled |
| Quick Start | Node.js Nodemailer, PHP PHPMailer, Golang examples |
| Custom Domain | TXT records: DKIM at `trx_ke._domainkey.<domain>`, SPF at root `v=spf1 mx include:spf.kirim.email ~all`, ownership TXT `sumo-verification=<token>`; Verify DNS settings; Pending then Verified |
| Activity Log | Summary counters Total Sent, Delivered, Bounced, Failed, Queued; date filter Today, Yesterday, This Week, This Month, Custom; Filters |
| Deliverability guide | Domain warm-up and spam avoidance guidance in docs |
| Suppression list | Frontend flag `VITE_EMAIL_SUPPRESSION_LIST_FEATURE` is `true` |
| Email Inbox | Dashboard route exists; not covered by official docs |

## Sumopod AI and Chat

| Area | Details |
| --- | --- |
| API base URL | `https://ai.sumopod.com/v1` |
| Compatibility | OpenAI-compatible chat completions endpoint `POST /v1/chat/completions`; docs use `model: "gpt-4o-mini"` as example |
| Modality | Text generation only per docs; Chat Image, Speech, Video tabs marked coming soon |
| Zero Data Retention | Official landing page states all SumoPod AI models carry ZDR badge, prompts are not retained, only billing metadata kept |
| AI Balance | Separate USD balance; fund from main Sumopod Credit with presets $5, $10, $25, $50 or custom amount; live exchange rate shown |
| API keys | Prefix `sk-`; name letters and numbers only, no spaces; optional USD credit limit blank for unlimited; optional model restriction; shown once; requires AI Balance first |
| Usage and billing | AI Usage page shows period cost, daily cost USD, token breakdown on hover, request logs; transactions page exists; AI keys have usage stats, rotate key action, blocked state |
| Subscription | Dashboard route and feature flag `AI_SUBSCRIPTION_FEATURE`; observed UI has plan, 30 RPM, 3 parallel, available models table with input/output price per 1M and RPM |
| Rate and spend controls | Troubleshooting names balance, key status, usage quota spend or rate limit, model restriction as block reasons |
| Model list | Dynamic from API; docs example uses `gpt-4o-mini`; observed frontend has pricing logic for `deepseek-v4-pro` peak and off-peak, `qwen3.7-flash` tiered pricing, and special `deepseek-v4.1-flash:night` availability 20:00 to 08:00 WIB |
| Peak hours observed | Peak 08:00 to 11:00 and 13:00 to 17:00 UTC+7; other hours off-peak |
| Public discount endpoint snapshot | `GET https://api-gate-v2.sumopod.com/webhook/sumopod/ai/model-discounts` returned IDs including `MiniMax-M2.7-highspeed`, `MiniMax-M3.1-Flash-Preview`, `glm-5.2`, `glm-5.3-flash`, `deepseek-v4.1-flash:netra`, `deepseek-v4.1-flash-1017`, `deepseek-v4.1-flash-1017:tencent`, `deepseek-v4.1-flash:night`, `deepseek-v4-flash`, `deepseek-flash` |
| Chat | Text tab, model selector, New Chat, Export all, Import; billed from AI Balance |
| Full model catalog | Not found in official docs; dashboard fetches dynamically |

## Managed Payment

Sumopod's own payment gateway product, separate from the main Sumopod Credit wallet. Every account has a default Project with an API key.

| Area | Details |
| --- | --- |
| Modes | Sandbox by default with fake data; Live after Register for Live Access and business verification; API keys, webhook secrets, redirect URLs configured separately per mode |
| Create payment | `POST https://api-pay-sandbox.sumopod.com/api/v1/payments`, live host `api-pay.sumopod.com`; header `X-Api-Key`; JSON body fields `order_id`, `amount`, `currency` (`IDR`), `payment_method_type_code` (`QRIS`) |
| Response | Returns `payment_link_url` and `payment_code`; redirect customer to link or show code |
| Supported method | QRIS only on snapshot; fee 0.7% plus Rp 300; settles to Available Balance after about 2 days |
| Fee settings | Default fee deducted from merchant proceeds; toggle Charge fee to customer adds fee on top |
| Redirect URLs | Default Success Return URL and Cancel Return URL accept `https://`, `http://`, or custom app scheme; overridable per payment with `success_return_url` and `cancel_return_url` |
| Webhook | Configure URL and Save and Test; events `payment.completed`, `payment.failed`, `payment.expired`; endpoint must return 2xx within 10 seconds; failed deliveries visible and resendable in Webhooks tab |
| Webhook verification | Svix headers `svix-id`, `svix-timestamp`, `svix-signature` with signing secret `whsec_...`, or simple `X-Webhook-Token` compared to token `whtok_...`; secrets revealable and rotatable |
| Webhook payload | Sample includes `payment_id`, `order_id`, `amount`, `fee`, `net_amount`, `status`, `paid_at`, `settled_at` |
| Wallet Balance | Buckets Available, Pending, Hold, Frozen |
| Withdrawals | Cash out Available Balance to registered bank account; example limit Rp 12.500 to Rp 10.000.000 per request; fee Rp 2.500; statuses Pending, Processing, Succeeded, Failed, Rejected; optional note |
| Dashboard routes | Businesses, face verification, KYC form, payments, settings, webhooks, withdrawals |

## Cloud Payments

| Area | Details |
| --- | --- |
| Purpose | Top up external third-party cloud provider accounts, for example AI providers, from Sumopod with IDR payment methods |
| Flow | Products tab, choose provider, Top Up Now, Link Account Now with UIN or Account ID or register new provider account |
| Amounts | Presets $5, $10, $25, $50, $100; custom $5 to $500; bonus credits on some amounts |
| Payment summary | Exchange rate, service fee if any, total in Rupiah |
| Payment methods | QRIS; Virtual Account and Card availability varies by provider |
| Transactions | Transactions tab lists top-up history |
| Scope | Not an embeddable payment gateway or SDK for the user's own app |

## API Services

Separate product at `api-services.sumopod.com` behind a gateway. Official OpenAPI is version `v1` and describes enabled API services.

| Tag | Endpoints |
| --- | --- |
| Rumah Sakit | `GET /api/v1/rumah-sakit`, `GET /api/v1/rumah-sakit/{code}` |
| Sekolah | `GET /api/v1/sekolah`, `GET /api/v1/sekolah/{npsn}` |
| Universitas | `GET /api/v1/universitas`, `GET /api/v1/universitas/{id}` |
| Wilayah | `GET /api/v1/wilayah/provinsi`, `/{kode}`, `/{kode}/kota`; `GET /api/v1/wilayah/kota`, `/{kode}`, `/{kode}/kecamatan`; `GET /api/v1/wilayah/kecamatan`, `/{kode}`, `/{kode}/kelurahan`; `GET /api/v1/wilayah/kelurahan`, `/{kode}` |

| Area | Details |
| --- | --- |
| Auth | `x-api-key` header with compact JWT signed by Platform Admin API, no `Bearer` prefix |
| Key storage | Platform Admin API returns raw JWT once; persistent storage keeps bounded prefix hint `jwt_<8-char-front>...<8-char-back>` and salted hash material |
| Subscription | Dashboard API Services tabs include Services, Keys, Quick Start, Test, Subscription, Usage, Settings; observed key page requires active subscription before issuing a key |
| OpenAPI note | Disabled or unrouted services are omitted from the OpenAPI document based on platform catalog and gateway route configuration |

## Support, account settings, and observed surfaces

| Surface | Details |
| --- | --- |
| Support tickets | Categories Technical issue, Billing and invoice, Feature request, Other; urgency Low, Normal, Urgent; related service; up to 5 images, 10 MB each, PNG/JPG/WEBP/GIF; statuses Open, Awaiting reply, Resolved |
| Settings | Profile first name, last name, email read-only, company, website; Customer Information for invoices: full name, company, address, city, province, country, postal code, phone number, mobile number |
| Security Advisor | Observed dashboard page for websites and resources; checks VPS, database, storage, AI keys, domains; flags expiry with auto-renew off, VPS firewall off or open to `0.0.0.0/0`, broad database allowlist, AI key without credit limit; runs URL scans with severity C/H/M/L and pass/fail checks; no docs page |
| Learn | Courses, videos, webinars routes in dashboard bundle; no docs page |
| Pods | Pod list, create, details routes in dashboard bundle; backed by sample `dummyPods` data in frontend; not documented |
| Social API | Sidebar menu opens modal pointing to WhatsApp API at `kirimdev.com`; no docs page |
| Affiliate | Frontend references affiliate summary, transactions, verify endpoints under `api-gate.sumopod.com`; no docs page |
| Status page | Better Stack page reports Dashboard and overall services status; no docs page |

## Authentication and account model

| Area | Details |
| --- | --- |
| Login methods | Google sign-in or email address with OTP: enter email, complete Turnstile security verification, click Send Verification Code, enter emailed code. No password |
| Sign-up methods | Google sign-up or email sign-up with First Name, Last Name, Company Name, Email, Turnstile verification |
| Password handling | No account password in documented auth flow; email cannot be changed in Settings per observed Settings UI |
| Dashboard authorization | No bearer token documented for platform dashboard; product API key types exist for Sumopod AI (`sk-`), API Services (compact JWT), Object Storage access keys, Managed Payment `X-Api-Key`, SMTP credentials |
| Resource ownership | Resources belong to the signed-in account; docs describe singular "your account", no member or team concept |
| Organizations | No organization, team, workspace, member invite, or RBAC management found in official docs or frontend strings |
| Plans | No account-level subscription plan documented; billing is per resource monthly plan or tier |
| Business verification | Managed Payment Live requires business verification; observed feature flags include company KYC, Didit KYC, multi-business, and face verification routes |
| Technical identity | Observed frontend CSP references Supabase host `dhsrwbufpdvuptdzeieo.supabase.co`; docs do not specify session TTL or token format |

## Billing and payments

| Balance or flow | Details |
| --- | --- |
| Sumopod Credit | Main wallet in IDR, pays for VPS, Apps, Database, Storage, Domains, and other services |
| Top-up amounts | Presets 50.000, 100.000, 200.000 or custom amount |
| Top-up methods | QRIS, Virtual Account such as Mandiri and BNI, E-Wallet such as Dana and Shopee, Card Visa and Mastercard |
| Receipts | Payments tab lists transactions and receipts |
| Vouchers | Redeem button next to Topup |
| Refund and withdrawal rule | Sumopod Credit is not real money, cannot be refunded or withdrawn once added |
| AI Balance | Separate USD wallet funded by converting Sumopod Credit; presets $5, $10, $25, $50; exchange rate shown; insufficient credit shown in dialog; used only for AI |
| Email Credit Balance | Separate balance for SMTP, counted per email sent; Top Up Credits button |
| Managed Payment Wallet | Separate merchant wallet with Available, Pending, Hold, Frozen; bank withdrawals allowed with minimum, maximum, and fee |
| Cloud Payment | Pays external cloud providers, not added to Sumopod Credit |
| Auto renewal | Per-resource toggle; VPS runs 3 days before expiry and charges default payment method; VPS NAT auto renewal saved but not active yet |

## Monitoring, logs, and observability summary

| Product | Monitoring and logs |
| --- | --- |
| VPS | Usage tab for bandwidth; Web Console; Restart; docs troubleshooting covers OS firewall; observed logs route |
| VPS NAT | Ports status, domain status, specs and expiry; no resource metric docs |
| Apps | Monitor tab CPU, memory, storage, network; Logs live stream; Recent Deployments status and duration |
| Shared Database | Monitor tab active connections, DB size, cache hit ratio, query performance, Live status; Backups 7 day list with download |
| Dedicated Database | Monitoring, logs, file manager, web console flags off on snapshot; only creation documented |
| Object Storage | Usage tab storage used against limit; File Browser |
| Domains | DNS records and status; Security Advisor checks expiry and auto-renew |
| SMTP | Activity Log counters and date filters; custom domain verification status |
| Sumopod AI | Usage period cost, daily cost USD, token breakdown, request logs, transactions, key usage; key block reasons |
| Managed Payment | Webhooks delivery log and resend, withdrawal statuses, payment transactions |
| API Services | Usage and request testing tabs observed; no details in docs |
| Account wide | Security Advisor resource checks and URL scans; status page at `status.sumopod.com` |

## Limits and quotas summary

| Product | Limit |
| --- | --- |
| VPS | Root password 12 to 30 chars, at least 3 character classes; name minimum 3 chars; egress quota hard cap; no downgrade; delete only after suspension |
| VPS NAT | Hostname max 32 chars; password min 8 chars; reset 8 to 64 chars no spaces; reset once per day; TCP port mappings only; domain name 3 to 40 chars; domain count limit; no upgrade/downgrade |
| Apps | n8n minimum 1C1G for chatbot or AI agent; upgrade only; custom domain uses plain A record; image version edit only documented |
| Shared Database | Storage 1 to 20 GB; backups last 7 days; automatic daily only; no manual backup |
| Dedicated Database | Storage max depends on flavor; larger flavors may be out of stock |
| Object Storage | 10 GB to 2 TB; CORS via support |
| SMTP | Port 465 SSL; up to 5 attachments per support ticket is separate support limit; custom domain needs 3 DNS records |
| Sumopod AI | API key name alphanumeric no spaces; optional USD credit limit; model restriction optional; text only; Chat Image/Speech/Video not available yet; special `deepseek-v4.1-flash:night` available 20:00 to 08:00 WIB |
| Managed Payment | QRIS only; fee 0.7% plus Rp 300; settlement about 2 days; webhook 2xx within 10 seconds; withdrawal example min Rp 12.500 max Rp 10.000.000 per request, fee Rp 2.500 |
| Cloud Payment | Preset $5 to $100; custom $5 to $500 |
| API Services | `x-api-key` compact JWT without Bearer; active subscription required for key issuance per observed UI |
| Support | Up to 5 images, 10 MB each, PNG/JPG/WEBP/GIF |

## Mapping to Sumoslop scope

Source for Sumoslop scope: `PROJECT_BRIEF.md` and known gaps in `docs/api.md`.

| Area | Sumopod reference | Sumoslop state or requirement | Gap or note |
| --- | --- | --- | --- |
| P0 Auth and dashboard | Passwordless email OTP or Google, Turnstile, profile and customer billing details | Password login with session cookie, profile management | Optional parity: OAuth, OTP, Turnstile. Phone field is a known Sumoslop gap; Sumopod Settings includes phone and mobile |
| P0 Wallet and billing | Main IDR credit wallet, multiple top-up methods, receipts, vouchers, non-refundable and non-withdrawable | Wallet balance, transaction history, top-up, sandbox and Sumopod Managed Payment providers, ledger, audit | Sumopod adapter implements create payment with `X-Api-Key`, `order_id`, QRIS, `payment_link_url`, Svix or `X-Webhook-Token` verification, and paid/failed/expired statuses. Tested with a fake provider server; live hosted sandbox not exercised without an API key |
| P0 Refunds and withdrawals | Main Sumopod Credit is non-refundable and non-withdrawable; Managed Payment merchant wallet does support withdrawals | No refunds or withdrawals; ledger kinds reserved | Current absence matches main Sumopod Credit. Withdrawals belong to the separate Managed Payment product if added later |
| P0 Plan tier | No account subscription tier documented; resource-level monthly plans | `plan` fixed to `free` | Not contradicted by Sumopod platform account model. Only change if account-level plan is added by requirement |
| P1 Container deployment | Template marketplace for n8n, n8n plus ffmpeg, Hermes, QwenPaw; region and plan tier; restart, logs, monitor, file manager, env vars, image version edit, custom domain, upgrade/renew, delete | Implemented: seeded allowlisted templates (`nginx`, `redis`, `worker`), real Docker containers via Docker Engine API over Unix socket/`DOCKER_HOST`, synchronous create/start/stop/restart/delete, lazy status reconcile, CPU 250–2000 mCPU and memory 128–2048 MB limits, per-user quota, console list/create/detail/templates pages | Sumopod marketplace templates, region/plan tiers, logs, monitor, file manager, env vars, image version edit, custom domain, upgrade/renew and arbitrary user images are out of P1 scope. Render free has no Docker daemon, so endpoints return `503 runtime_unavailable` there; real deployments need a Docker host/VPS |
| P1 AI marketplace | Dynamic model catalog, model pricing and usage, OpenAI-compatible API, API keys with spend limit and model restriction, separate USD AI balance, request logs, text Chat, ZDR | Implemented: seeded model catalog with IDR pricing, key lifecycle with one-time raw key, playground, OpenAI-compatible non-streaming gateway, usage log and wallet hold/settlement | Sumopod reference uses a separate USD AI balance and per-key limits/model restrictions; Sumoslop uses the existing IDR wallet, no streaming, no prompt/completion storage, and fake upstream by default. Hosted Sumopod AI call not exercised without a key |
| P2 Usage analytics | Per-product usage pages for AI, apps, VPS bandwidth, DB monitor, storage, SMTP activity | Brief requires usage analytics | Model after per-resource usage views. No single cross-product analytics page found in docs |
| P2 Resource monitoring | App metrics, VPS bandwidth, DB monitor, AI usage, SMTP activity, Security Advisor checks | Brief requires resource monitoring | Security Advisor and per-product metrics are reference. Dedicated DB logs and console are disabled on snapshot |
| P2 Audit logs | Not found in official docs or frontend strings | Brief requires audit logs | No Sumopod reference found. Design independently |
| P2 Admin dashboard | Not found in official docs; platform admin API implied only by API Services key issuance text | Brief requires admin dashboard | No Sumopod reference found. Design independently |
| Organizations and RBAC | No organization, team, invite, member, or RBAC management found | `organization` is synthetic personal org | Keep synthetic personal org unless new requirement. Sumopod reference does not justify team RBAC |
| Payment provider integration | Managed Payment sandbox and live, QRIS, webhook events, Svix or token verification, redirects, fee settings, withdrawal flow | Sumoslop implements `PAYMENT_PROVIDER=sumopod` for create payment and webhook settlement | Supports `X-Api-Key`, `order_id` as top-up UUID, `amount`, `currency`, `payment_method_type_code=QRIS`, optional return URLs, `payment_link_url` persistence, Svix and `X-Webhook-Token` verification, idempotency, amount checks, and paid/failed/expired statuses. `payment_code` is not displayed by the console. Merchant wallet and withdrawals are out of scope. Hosted sandbox not exercised without an API key |
| Adjacent Sumopod products | VPS, VPS NAT, Domains, Object Storage, SMTP, API Services, Cloud Payments, Security Advisor, Learn, Support | Not in current Sumoslop brief | Treat as out of scope or backlog. API Services is separate product with its own OpenAPI and subscription |

## Not found in official docs

- Organizations, teams, workspaces, member invites, and RBAC.
- Audit logs and admin dashboard for the main platform.
- Command-line interface for Sumopod platform management.
- A full platform management API specification. `docs.sumopod.com/api` is a placeholder, and only API Services has a real OpenAPI spec.
- Official changelog or blog on `sumopod.com` subdomains.
- A CDN product.
- Arbitrary container deployment from user-supplied Docker image or registry. Apps docs cover marketplace templates and editing the image version of an existing app.
- Container start and stop as separate actions beyond Restart, plus replicas and autoscaling.
- Scale-to-zero behavior.
- Full AI model catalog names and complete per-model live pricing in docs. These are loaded dynamically in the dashboard.
- AI image, speech, and video generation. Chat marks these tabs coming soon.
- Account-level subscription tiers or enterprise plans.
- Public detailed per-service status history on the status page snapshot.
- Team billing.
- Email Inbox functionality details beyond observed navigation.
- Pods functionality details. Route exists, but bundled sample data and no docs page.
