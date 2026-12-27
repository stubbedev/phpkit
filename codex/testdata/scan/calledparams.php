<?php

namespace Scan\CalledParams;

function calls(callable $c, int $n): mixed { return $c($n); }
function callsClosure(\Closure $c): mixed { return $c($c(1)); }
/** @param callable(): int $c */
function documented($c): int { return $c(); }
function untyped($c): mixed { return $c(); }
function returns(callable $c): callable { $c(); return $c; }
function stores(callable $c): void { static $kept; $c(); $kept = $c; }
function passes(callable $c): void { $c($c); }
function firstClass(callable $c): \Closure { return $c(...); }
function inArrow(callable $c): \Closure { return fn(): mixed => $c(); }
function inClosure(callable $c): \Closure { return function () use ($c): mixed { return $c(); }; }
function generates(callable $c): \Generator { yield $c(); }
function reads(callable $c): array { $c(); return func_get_args(); }
function compacts(callable $c): array { $c(); return compact('c'); }
function lists(callable $c): array { $c(); return \get_defined_vars(); }
function named(callable $c, string $name): mixed { $c(); return $$name; }
function never(callable $c): void {}
class Keeper
{
    public function __construct(private \Closure $promoted) { $promoted(); }
    public function calls(callable $c): mixed { return $c(); }
}
