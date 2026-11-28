/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./cmd/web/**/*.html", "./cmd/web/**/*.templ",
  ],
  theme: {
    screens: {
      sm: '640px',
      md: '768px',
      lg: '1024px',
      xl: '1280px',
    },
    extend: {
      colors: {
        primary: {
          DEFAULT: '#c2410c',
          dark: '#9a3412',
          emphasis: '#F6742F',
          hover: '#F46133',
          muted: '#F6b08A',
        },
        surface: {
          DEFAULT: '#F7EFEA',
        },
        accent: {
          DEFAULT: '#2FB1F6',
        },
      }
    },
  },
  safelist: [
    "-translate-x-full",
    "translate-x-0",
    "lg:translate-x-0",
    "lg:static",
    "lg:z-auto",
    "lg:shadow-none",
    "print-hidden",
    "print:max-w-none",
    "print:p-0",
    "print:shadow-none",
    "print:border-gray-800",
    "print:text-black",
    "print:bg-white",
    "print:bg-gray-100",
    "print:text-gray-700",
    "print:border-gray-300",
    "tabular-nums",
    "bg-primary-emphasis",
    "bg-primary-muted",
    "border-primary-muted",
    "max-lg:hidden",
    "lg:grid-cols-12",
    "lg:col-span-7",
    "lg:col-span-5",
    "lg:sticky",
    "lg:top-24",
    "lg:bottom-20",
    "lg:max-h-[calc(100dvh-10.5rem)]",
    "lg:overscroll-y-contain",
    "lg:hidden",
    "lg:flex",
    "lg:max-w-none",
  ],
  plugins: [],
}
