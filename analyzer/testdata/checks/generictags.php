<?php
namespace Checks\GenericTags;
class Plain {}
/** @template T */
class One { /** @param T $t */ public function __construct(public $t) {} }
/** @template K of int
 * @template V */
class Two { /** @param K $k
 * @param V $v */ public function __construct(public $k, public mixed $v) {} }
/**
 * @method Plain<int> a()
 * @method One<int, string> b()
 * @method Two<int> c()
 * @method Two<string, int> d()
 * @method void e(Plain<int> $p, One<int, int> $q)
 * @method One f()
 * @property Plain<int> $pa
 * @property One<int, string> $pb
 * @property-read Two<int> $pc
 * @property-write Two<string, int> $pd
 * @property One $pe
 */
class Tags {
  /** @var Plain<int> */
  const A = 1;
  /** @var One<int, string> */
  const B = 1;
  /** @var Two<int> */
  const C = 1;
  /** @var Two<string, int> */
  const D = 1;
  /** @var One */
  const E = 1;
  public function m(mixed $x): void {
    /** @var Plain<int> $x */
    echo gettype($x);
    /** @var One<int, string> $x */
    echo gettype($x);
    /** @var Two<int> $x */
    echo gettype($x);
    /** @var Two<string, int> $x */
    echo gettype($x);
    /** @var One $x */
    echo gettype($x);
    /** @var Plain<int> */
    $y = $x;
    /** @var array<Plain<int>> $z */
    foreach ($y as $z) {}
    /** @var Plain<int> $s */
    static $s;
  }
}
/** @var Plain<int> $top */
$top = json_decode('1');

/** @template K
 * @template V = string */ class Def {}
/** @template K
 * @template V
 * @implements \IteratorAggregate<K, V> */ class It implements \IteratorAggregate { public function getIterator(): \Iterator { return new \ArrayIterator([]); } }
class M {
  /** @var Two<int> */ public $p;
  /** @var array<Two<int>> */ public $pa;
  /** @var Def<int> */ public $d;
  /** @var It<int> */ public $i;
  /** @var \Generator<int> */ public $g;
  /** @var \ArrayObject<int> */ public $ao;
  /** @var \SplObjectStorage<\stdClass> */ public $so;
  /** @param Two<int> $x
   * @return Two<int>
   * @throws \Exception */
  function f($x) { return $x; }
  /** @param callable(Two<int>): Two<string> $x */
  function g($x): void { /** @var array<Two<int>> $z */ $z = $x; /** @var Two<int> */ $q = $x; /** @var It<int> $w */ $w = $x; /** @var \Traversable $tr */ $tr = $x; /** @var \ArrayObject $a2 */ $a2 = $x; /** @var list<One> $lo */ $lo = $x; /** @var One|null */ $on = $x; }
  /** @var list<One> */ const C = [];
  /** @var Two<int>|null */ const C2 = null;
}
/** @param Two<int> $x
 * @return Two<int> */
function h($x) { return $x; }
/** @template T of Two<int> */ class Bd {}
/** @mixin Two<int> */ class Mx {}
