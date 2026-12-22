<?php

namespace App\UntypedClosures;

use Closure;

/** @param Closure(int): int $f */
function typed(Closure $f): int { return $f(1); }

/** @param array<string, Closure(int): int> $f */
function typedItems(array $f): int { return count($f); }

function bare(callable $f): void { $f(); }

/** @return Closure(int): int */
function made(): Closure
{
    return fn ($i) => $i;
}

function madeUntyped(): Closure
{
    return function ($i) { return $i; };
}

final class Table
{
    /** @var array<int, Closure> */
    public array $rules = [];

    /** @var array<int, int> */
    public array $stack = [];

    public function fill(): void
    {
        $this->rules = [
            1 => static function ($self, $at) { $self->stack[$at - 1] = 2; },
            2 => static fn (int $a) => $a,
            3 => static fn (int $a): int => $a,
        ];
    }

    public function read($at, mixed $key, int $known): void
    {
        echo $this->stack[$at];
        echo $this->stack[$at - 1];
        echo $this->stack[$key];
        echo $this->stack[$known];
        echo $this->stack[$known - 1];
    }

    public function checked($at): void
    {
        if (isset($this->stack[$at])) {
            echo $this->stack[$at];
        }
    }
}

typed(fn ($i) => $i);
typed(function ($i, $extra) { return $i; });
typedItems(['a' => fn ($i) => $i]);
bare(function ($i) {});
bare(...)(fn ($i) => 1);
/** @param int $i */
$documented = function ($i) { return $i; };
$inner = /** @param int $i */ function ($i) { return $i; };
$plain = function ($i, $j = 1, ...$rest) { return 1; };
$arrow = fn ($i) => fn ($j) => 1;
$nothing = function () {};
usort($list, fn ($a, $b) => 1);
echo $documented(1), $inner(1), $plain(1), $arrow(1)(2);
