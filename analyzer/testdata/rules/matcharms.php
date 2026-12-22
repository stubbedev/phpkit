<?php

namespace Matches;

enum S
{
    case A;
    case B;
}

function nothing(): void
{
}

/** @param 1|2|3 $u */
function m(int $i, string $s, int $u, S $e, bool $b, ?string $n, mixed $any): void
{
    $x = match ($i) { 'a' => 1, default => 2 };
    $x = match ($s) { 1 => 1, 'a' => 3, default => 2 };
    $x = match ($u) { 1 => 1, 2 => 2, 3 => 3 };
    $x = match ($u) { 1 => 1, 2 => 2, 3 => 3, default => 4 };
    $x = match ($u) { 1 => 1, 1 => 2, default => 4 };
    $x = match ($u) { 1, 2 => 1, 3 => 2, 4 => 3 };
    $x = match ($e) { S::A => 1, S::B => 2 };
    $x = match ($e) { S::A => 1, S::B => 2, default => 3 };
    $x = match ($e) { S::A => 1, S::A => 2, S::B => 3 };
    $x = match ($b) { true => 1, false => 2 };
    $x = match ($n) { null => 1, 'a', null => 2, default => 3 };
    $x = match ($n) { 5 => 1, default => 3 };
    $x = match ($any) { 5 => 1, 5 => 3, default => 2 };
    $x = match (true) { $i > 1 => 1, $i <= 1 => 3 };
    $x = match (true) { is_int($i) => 1, default => 3 };
    $x = match (true) { is_string($i) => 1, default => 3 };
    $x = match (true) { $i => 1, default => 3 };
    $x = match (strlen($s)) { 'x' => 1, 3 => 3, 3 => 4, default => 3 };
    $x = match ($i) { 1 => nothing(), default => nothing() };
    match ($i) { 1 => nothing(), default => nothing() };
    $x = match (gettype($any)) { 'integer' => 1, 'nope' => 2, default => 3 };
}

/** @template T
 * @template U */
enum Generic
{
    case A;
}

class Dyn
{
    public const A = 1;

    public function f(int $i, string $s, ?string $n, mixed $m, object $o, array $l, int|string $u): void
    {
        self::{$i};
        self::{$s};
        self::{$n};
        self::{$m};
        self::{$u};
        new $i();
        new $s();
        new $o();
        new $l();
        new $n();
        new $u();
        new $m();
    }
}
