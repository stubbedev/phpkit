<?php
namespace ReadLastWritten;
final class Keeper
{
    public function __construct(private int &$kept) {}
    public function tenth(): int { $this->kept = 10; return 100; }
}
function tenth(int &$n): int { $n = 10; return 100; }
function captured(): int { $k = 1; $f = function () use (&$k) { $k = 10; return 100; }; $x = $k + $f(); return $x; }
function capturedText(): string { $k = 'a'; $f = function () use (&$k) { $k = 'b'; return 'x'; }; $x = $k . $f(); return $x; }
function calledAtOnce(): int { $k = 1; $x = $k + (function () use (&$k) { $k = 10; return 100; })(); return $x; }
function passed(): int { $k = 1; $x = $k - tenth($k); return $x; }
function madeFrom(): int { $k = 1; $x = $k - (new Keeper($k))->tenth(); return $x; }
function kept(): int { $k = 1; $o = new Keeper($k); $x = $k + $o->tenth(); return $x; }
function compared(): bool { $k = 1; $f = function () use (&$k) { $k = 100; return 100; }; $x = $k === $f(); return $x; }
function twice(): int { $k = 1; $f = function () use (&$k) { $k = 10; return 100; }; $x = $k + $f() + $k; return $x; }
function container(): int { $k = [1, 2]; $f = function () use (&$k) { $k = [3, 4]; return 0; }; $x = $k[$f()]; return $x; }
function added(): int { $k = 1; $f = function () use (&$k) { $k = 10; return 100; }; $k += $f(); return $k; }
function item(): int { $k = [1]; $f = function () use (&$k) { $k = [10]; return 100; }; $x = $k[0] + $f(); return $x; }
function cast(): int { $k = 1; $f = function () use (&$k) { $k = 10; return 100; }; $x = (int) $k + $f(); return $x; }
function listed(): array { $k = 1; $f = function () use (&$k) { $k = 10; return 100; }; $x = [$k, $f()]; return $x; }
function before(): int { $k = 1; $f = function () use (&$k) { $k = 10; return 100; }; $x = $f() + $k; return $x; }
function decided(): bool { $k = 0; $f = function () use (&$k) { $k = 10; return 100; }; $x = $k && $f(); return $x; }
echo json_encode([captured(), capturedText(), calledAtOnce(), passed(), madeFrom(), kept(), compared(), twice(), container(), added(), item(), cast(), listed(), before(), decided()]), "\n";
