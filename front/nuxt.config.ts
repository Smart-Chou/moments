// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
    compatibilityDate: '2024-04-03',
    devtools: {enabled: false},
    modules: ["@nuxt/ui", '@nuxt/icon', '@nuxtjs/color-mode', '@vueuse/nuxt', 'dayjs-nuxt'],
    ssr: false,
    dayjs: {
        locales: ['zh'],
        defaultLocale: 'zh'
    },
    icon: {
        clientBundle: {
            scan: {
                globInclude: ['**/*.{vue,jsx,tsx,ts}', 'node_modules/@nuxt/ui/**/*.js'],
                globExclude: ['.*', 'coverage', 'test', 'tests', 'dist', 'build'],
            },
        },
    },
    tailwindcss: {
        config: {
            theme: {
                extend: {
                    width: {
                        'sidebar': 'var(--m-sidebar-w)',
                        'list': 'var(--m-list-w)',
                        'content': 'var(--m-content-w)',
                        'content-focus': 'var(--m-content-w-focus)',
                        'window': 'var(--m-window-w)',
                    },
                    inset: {
                        /* 普通模式：右栏左边缘 = 视口中心 - 窗口宽/2 + 左栏 + 中栏 */
                        'm-content-half': 'calc(50% - (var(--m-window-w) / 2) + var(--m-sidebar-w) + var(--m-list-w))',
                        /* 专注模式：容器宽即右栏宽，直接取半宽 */
                        'm-content-half-focus': 'calc(50% - (var(--m-content-w-focus) / 2))',
                    },
                },
            },
            safelist: [
                'grid-cols-1',
                'grid-cols-3',
            ]
        }
    },
    vue: {
        compilerOptions: {
            isCustomElement: (tag:string) => ['meting-js'].includes(tag),
        },
    },
    app: {
        head: {
            meta: [
                { name: "viewport", content: "width=device-width, initial-scale=1, user-scalable=no" },
                { charset: "utf-8" },
            ],
            link: [
                {href: `/css/APlayer.min.css`, rel: 'stylesheet'},
            ],
            script: [
                {src: `/js/APlayer.min.js`, type: 'text/javascript', async: true, defer: true},
                {src: `/js/Meting.min.js`, type: 'text/javascript', async: true, defer: true},

            ]
        }
    },
    vite: {
        server: {
            proxy: {
                "/api": {
                    target: "http://localhost:37892",
                },
                "/upload": {
                    target: "http://localhost:37892",
                },
                "/feed": {
                    target: "http://localhost:37892",
                },
                "/swagger": {
                    target: "http://localhost:37892",
                },
            },
        },
        build: {
            rollupOptions: {
                output: {
                    hashCharacters: 'base36'
                }
            }
        }
    }
})
