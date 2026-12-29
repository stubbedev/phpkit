<?php

declare(strict_types=1);

namespace Undeclared\LambdasChosen;

/** @param array{done?: callable(string): void} $on */
function listen(array $on): void
{
    if (isset($on['done'])) {
        $on['done']('x');
    }
}

/** @param callable(string): void $on */
function heard(callable $on): void
{
    $on('x');
}

/** @param array{sum?: callable(int): int, all?: list<callable(int): string>} $on */
function counted(array $on): int
{
    return isset($on['sum']) ? $on['sum'](1) : 0;
}

function calls(bool $loud, int $kind): void
{
    listen(['done' => static fn ($t) => print $t]);
    heard(static fn ($t) => print $t);
    heard($loud ? static fn ($t) => print $t : static fn ($t) => print strtoupper($t));
    listen(['done' => $loud ? static function ($t): void { echo strtoupper($t); } : static function ($t): void { echo $t; }]);
    listen(['done' => match ($kind) { 1 => static function ($t): void { echo strtoupper($t); }, default => static function ($t): void { echo $t; } }]);
    counted(['sum' => $loud ? static fn ($n) => $n + 1 : static fn ($n) => intdiv($n, 2)]);
    counted(['all' => $loud ? [static fn ($n) => dechex($n)] : []]);
    counted(['sum' => $made = static fn ($n) => $n + 1]);
}
