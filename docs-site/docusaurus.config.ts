import {themes as prismThemes} from 'prism-react-renderer';

import type {Config} from '@docusaurus/types';
import type * as Preset from '@docusaurus/preset-classic';

const config: Config = {
  title: 'go-buildinfo',
  tagline: 'Go application build information',

  favicon: 'img/favicon.ico',

  url: 'https://whicu.github.io',
  baseUrl: '/go-buildinfo/',

  organizationName: 'WhiCu',
  projectName: 'go-buildinfo',

  trailingSlash: false,

  onBrokenLinks: 'throw',

  i18n: {
    defaultLocale: 'ru',
    locales: ['ru'],
  },

  presets: [
    [
      'classic',
      {
        docs: {
          sidebarPath: './sidebars.ts',
          routeBasePath: '/',

          editUrl:
            'https://github.com/WhiCu/go-buildinfo/tree/main/docs-site/docs/',
        },

        blog: false,

        theme: {
          customCss: './src/css/custom.css',
        },
      } satisfies Preset.Options,
    ],
  ],

  themeConfig: {
    image: 'img/docusaurus-social-card.jpg',

    colorMode: {
      respectPrefersColorScheme: true,
    },

    navbar: {
      title: 'go-buildinfo',

      logo: {
        alt: 'go-buildinfo logo',
        src: 'img/logo.svg',
      },

      items: [
        {
          type: 'docSidebar',
          sidebarId: 'docsSidebar',
          position: 'left',
          label: 'Документация',
        },
        {
          href: 'https://github.com/WhiCu/go-buildinfo',
          label: 'GitHub',
          position: 'right',
        },
      ],
    },

    footer: {
      style: 'dark',

      links: [
        {
          title: 'Документация',
          items: [
            {
              label: 'Обзор проекта',
              to: '/',
            },
          ],
        },

        {
          title: 'Проект',
          items: [
            {
              label: 'GitHub',
              href: 'https://github.com/WhiCu/go-buildinfo',
            },
            {
              label: 'Releases',
              href: 'https://github.com/WhiCu/go-buildinfo/releases',
            },
          ],
        },
      ],

      copyright: `Copyright © ${new Date().getFullYear()} WhiCu. Built with Docusaurus.`,
    },

    prism: {
      theme: prismThemes.github,
      darkTheme: prismThemes.dracula,
    },
  } satisfies Preset.ThemeConfig,
};

export default config;