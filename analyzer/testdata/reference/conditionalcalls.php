<?php
namespace Conditionalcalls;
use function PHPStan\dumpType;
class Px { }
trait W {
    /**
     * @template TUP
     * @template TUR
     *
     * @param  (\Closure($this): TUP)|TUP|null  $value
     * @param  (callable($this, TUP): TUR)|null  $callback
     * @param  (callable($this, TUP): TUR)|null  $default
     * @return $this|TUR
     */
    public function unless($value = null, ?callable $callback = null, ?callable $default = null) { return $this; }
}
/** @template T */
class C { use W;
  /** @return static */
  function filter() { return $this; }
  function run(mixed $f): void {
    dumpType($this->unless($f == null));
    $this->unless($f == null)->filter();
  }
}
/** @template T
 *  @param T|null $a
 *  @return T */
function one($a = null) { return $a; }
/** @template T
 *  @param callable(): T $a
 *  @return array<T> */
function two(?callable $a = null) { return []; }
function run(): void {
  one()->foo();
  dumpType(one());
  $x = one(); $x->foo();
  foreach (two() as $v) { $v->foo(); dumpType($v); }
}
