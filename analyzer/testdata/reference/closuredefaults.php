<?php
namespace Closuredefaults;
use function PHPStan\dumpType;
/**
 * @template TKey of array-key
 * @template-covariant TValue */
class Col {
    /** @param  iterable<TKey, TValue>|null  $items */
    public function __construct($items = []) { }
    /** @param (callable(TValue, TKey): bool)|TValue|string  $key */
    public function every($key, mixed $o = null, mixed $v = null): bool { return true; }
}
class M {
    /**
     * @param  callable|array<string, mixed>|null  $callback
     * @return void
     */
    protected function r($callback)
    {
        if (! is_array($callback) || is_callable($callback)) {
            return;
        }
        dumpType($callback);
        $c = new Col($callback);
        dumpType($c);
        $c->every(function ($e, $p) { dumpType($p); return true; });
        fn ($object) => (new Col($callback))->every(function ($e, $p) { dumpType($p); return true; });
    }
    /** @param callable $c */
    function s($c): void { if (is_array($c)) { dumpType($c); dumpType(new Col($c));
        (new Col($c))->every(function ($e, $p) { dumpType($e); dumpType($p); return true; });
 } }
}
