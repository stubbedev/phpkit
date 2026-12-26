<?php

namespace RefusedFurther;

use BcMath\Number;

function drawn(): \GMP { return gmp_random_range(3, 1); }
/** @param non-empty-string $s */
function next(string $s): string { return str_increment($s); }
/** @param non-empty-string $s */
function previous(string $s): string { return str_decrement($s); }
function root(Number $n): Number { return $n->sqrt(5); }
function usesRoot(): Number { return root(new Number('-1')); }
/** @param non-empty-string $s */
function domain(string $s): string|false { return textdomain($s); }
/** @param non-empty-string $s */
function caught(string $s): ?string
{
    try {
        return str_increment($s);
    } catch (\ValueError) {
        return null;
    }
}

function bits(): \GMP { return gmp_random_bits(8); }
function knownDomain(): string|false { return textdomain('messages'); }
/** @param int<1, max> $n */
function bytes(\Random\Randomizer $r, int $n): string { return $r->getBytes($n); }
