<?php

namespace InitializedStatics {
    function d(): void { static $p = 1; $q = $p; echo $q; $p = 2; }
    function e(): void { static $p = 1; $q = $p; echo $q; $p++; }
    function g(): void { static $p = []; $q = $p; echo count($q); $p[] = 1; }
    function g3(): void { static $p = []; $q = $p; $q[] = 1; echo count($q); }
    function h(): void { static $p = null; $q = $p; echo $q; }
    function i(): void { static $p = false; $q = $p; echo $q; $p = true; }
    function j(): void { static $p = [1 => 'a']; foreach ($p as $k => $v) { $q = $v; echo $q, $k; } }
    function k(): void { static $p = [1]; $q = $p; $f = function () use (&$p): void { $p = 1; }; $f(); }
    function l(): void { static $p = [1]; $q = $p; $f = function () use ($p): void { $p = 1; }; $f(); }
    function m(): void { static $p = [1]; $q = $p; unset($p[0]); }
    function n(): void { static $p = [1]; $q = $p; strlen($p[0]); }
    function o(array $r): void { static $p = 1; $q = $p; foreach ($r as $p) { } }
    function p(array $r): void { static $p = 1; $q = $p; [$a, $p] = $r; }
    function r(array $r): void { static $p = 1; $q = $p; $s = [&$p]; }
}

namespace TestedOffsets {
    function f(mixed $x): bool { return (bool) $x; }
    function a(mixed $m, int $i, bool $x): void { if (!is_subclass_of($m[$i], \ArrayObject::class) && !(is_subclass_of($m[$i], \ArrayIterator::class) && $x)) { f($m[$i]); } }
    function b(mixed $m, int $i, bool $x): void { if (!(is_subclass_of($m[$i], \ArrayIterator::class) && $x)) { f($m[$i]); } }
    function c(mixed $m, int $i, bool $x): void { if (!(is_subclass_of($m[$i], \ArrayIterator::class) && str_contains($m[$i], 'a'))) { f($m[$i]); } }
    function d(mixed $m, int $i, bool $x): void { if ($x || !is_subclass_of($m[$i], \ArrayIterator::class)) { f($m[$i]); } }
    function e(mixed $m, int $i, bool $x): void { if ($x && !(is_subclass_of($m[$i], \ArrayIterator::class) && $x)) { f($m[$i]); } }
    function g(mixed $m, int $i, bool $x): void { if (!is_subclass_of($m[$i], \ArrayObject::class) && !is_subclass_of($m[$i], \ArrayIterator::class)) { f($m[$i]); } }
    function single(mixed $m, int $i): void { if (!is_subclass_of($m[$i], \ArrayObject::class)) { f($m[$i]); } }
    function either(mixed $m, int $i): void { if ($m[$i] instanceof \ArrayObject || f($m[$i])) { echo 1; } }
    final class Nested {
        private static array $table = [];
        public static function beneathStatic(string $c, string $m): void {
            if (isset(self::$table[$c][$m])) { self::$table[$c][$m][2] = $c; } else { self::$table[$c][$m] = [$c, $c, '']; }
        }
        public static function beneath(string $c, string $m, array $r): array {
            if (isset($r[$c][$m])) { $r[$c][$m][2] = $c; }
            if (isset($r[$c])) { $r[$c][2] = $c; }
            return $r;
        }
        public static function destructured(mixed $m): void {
            [$a, , $b] = $m['a'] ??= self::beneath('a', 'b', []);
            echo $a, $b;
        }
    }
}
