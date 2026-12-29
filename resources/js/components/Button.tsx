import type { ComponentProps } from 'react';

const VARIANTS = {
    primary: 'bg-emerald-700 text-white hover:bg-emerald-800',
    neutral: 'bg-gray-800 text-white hover:bg-gray-700',
    danger: 'bg-red-700 text-white hover:bg-red-800',
    outline: 'border border-gray-300 bg-white text-gray-700 hover:bg-gray-100',
};

interface Props extends Omit<ComponentProps<'button'>, 'className'> {
    variant?: keyof typeof VARIANTS;
}

export default function Button({ variant = 'primary', type = 'submit', ...props }: Props) {
    return (
        <button
            type={type}
            className={`inline-flex h-11 min-w-24 cursor-pointer items-center justify-center rounded-lg px-5 text-sm font-semibold whitespace-nowrap shadow-sm transition active:translate-y-px focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-emerald-600 disabled:pointer-events-none disabled:opacity-50 ${VARIANTS[variant]}`}
            {...props}
        />
    );
}
