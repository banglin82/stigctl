// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://banglin82.github.io',
  base: '/stigctl',
  integrations: [
    starlight({
      title: 'stigctl',
      description:
        'Enterprise Linux STIG lifecycle CLI with embedded Yip remediation, Goss validation, exception policy management, and CKLB 1.0 export.',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/banglin82/stigctl' }],
      editLink: { baseUrl: 'https://github.com/banglin82/stigctl/edit/main/docs/' },
      sidebar: [
        {
          label: 'Getting Started',
          items: [
            { slug: 'getting-started/overview', label: 'Overview & Architecture' },
            { slug: 'getting-started/installation', label: 'Installation' },
            { slug: 'getting-started/quickstart', label: 'Quickstart' },
          ],
        },
        {
          label: 'Guides',
          items: [
            { slug: 'guides/baselines', label: 'Baselines & XCCDF Import' },
            { slug: 'guides/remediation-and-validation', label: 'Remediation & Validation' },
            { slug: 'guides/profiles-and-exceptions', label: 'Profiles & Exceptions' },
            { slug: 'guides/remote-inventory', label: 'Remote SSH Inventory Scanning' },
            { slug: 'guides/ci-and-releases', label: 'CI Integration & Releases' },
          ],
        },
        {
          label: 'Reference',
          items: [{ slug: 'reference/cli', label: 'CLI Reference' }],
        },
      ],
    }),
  ],
});
