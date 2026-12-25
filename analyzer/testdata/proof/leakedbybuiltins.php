<?php
namespace LeakedByBuiltins;

function pad(int $n): string { return str_repeat('-', $n); }
function usesPad(): string { return pad(5); }

function broken(): string { return str_repeat('-', -5); }
function usesBroken(): string { return broken(); }

function half(int $n): int { return intdiv(8, $n); }
function usesHalf(): int { return half(2); }

function pairs(array $a, array $b): array { return array_combine($a, $b); }
function usesPairs(): array { return pairs([1], [2]); }

function named(string $n): mixed { return constant($n); }
function usesNamed(): mixed { return named('PHP_EOL'); }

function guarded(int $n): string { return $n < 0 ? '' : str_repeat('-', $n); }
function usesGuarded(): string { return guarded(5); }

function fixed(): string { return str_repeat('-', 5); }
function usesFixed(): string { return fixed(); }

/** @param positive-int $n */
function documented(int $n): string { return str_repeat('-', $n); }
function usesDocumented(): string { return documented(5); }

function halved(int $n): int { return intdiv($n, 2); }
function usesHalved(): int { return halved(2); }

function byDefault(string $text, string $encoding = 'UTF-8'): int { return mb_strlen($text, $encoding); }
function usesDefault(): int { return byDefault('a'); }

function caught(int $n): string
{
    try {
        return str_repeat('-', $n);
    } catch (\ValueError) {
        return '';
    }
}
function usesCaught(): string { return caught(5); }
