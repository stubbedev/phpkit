<?php
namespace Everyoverloads;
use function PHPStan\dumpType;
/**
 * @template TKey of array-key
 * @template TValue */
class Col {
    /** @param  iterable<TKey, TValue>|null  $items */
    public function __construct($items = []) { }
    /** @param (callable(TValue, TKey): bool)|TValue|string  $key */
    public function every($key, mixed $o = null, mixed $v = null): bool { return true; }
    /** @param (callable(TValue, TKey): bool)|TValue  $key */
    public function e2($key, mixed $o = null, mixed $v = null): bool { return true; }
}
class M {
    /**
     * @param  callable|array<string, mixed>|null  $a
     * @param  array<string, mixed>  $b
     * @param  array<string, mixed>|null  $c
     * @param  Col<string, mixed>  $d
     */
    protected function r($a, $b, $c, $d): void
    {
        if (is_array($a) && !is_callable($a)) {
          (new Col($a))->every(function ($e, $p) { dumpType($p); return true; });
        }
        (new Col($b))->every(function ($e, $p) { dumpType($p); return true; });
        (new Col($c))->every(function ($e, $p) { dumpType($p); return true; });
        $d->every(function ($e, $p) { dumpType($p); return true; });
        $d->e2(function ($e, $p) { dumpType($p); return true; });
        if (!is_callable($b)) {
          (new Col($b))->every(function ($e, $p) { dumpType($p); return true; });
        }
        if (is_array($a)) {
          (new Col($a))->every(function ($e, $p) { dumpType($p); return true; });
        }
    }
}
