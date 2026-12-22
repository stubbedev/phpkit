<?php
namespace TemplateInference;

/** @template T */
class Box {
    /** @var T */ public $v;
    /** @param T $v */
    public function __construct($v) { $this->v = $v; }
    /** @return T */ public function get() { return $this->v; }
    /** @param T $v */ public function set($v): void { $this->v = $v; }
    /** @template U
     * @param callable(T): U $f
     * @return Box<U> */
    public function map(callable $f): Box { return new Box($f($this->v)); }
}
/** @template-covariant T */
class Co { /** @param T $v */ public function __construct($v) {} }
/** @template-contravariant T */
class Contra { /** @param T $v */ public function eat($v): void {} }
/** @template TKey of array-key
 *  @template TValue */
class Coll {
    /** @param iterable<TKey, TValue>|null $items */
    public function __construct($items = []) {}
    /** @template TK of array-key
     * @template TV
     * @param iterable<TK, TV> $x
     * @return static<TKey|TK, TValue|TV> */
    public function concat($x) { return new static($x); }
    /** @param TKey $k
     * @param TValue $v */
    public function put($k, $v): static { return $this; }
}
/** @template T of object
 * @template U = string */
class Def { /** @param T|null $x */ public function __construct($x = null) {} }

/** @template T
 * @param T $a
 * @param T $b
 * @return T */
function either($a, $b) { return $a; }
/** @template T
 * @param T $a
 * @return Box<T> */
function box($a) { return new Box($a); }
/** @template T
 * @param Box<T> $b
 * @param T $v
 * @return T */
function put($b, $v) { return $v; }
/** @template T
 * @param Box<T> $a
 * @param Box<T> $b
 * @return T */
function both($a, $b) { return $a->v; }
/** @template T
 * @param callable(T): void $f
 * @return T */
function contra($f) { throw new \Exception; }
/** @template T
 * @param callable(T): void $f
 * @param T $t
 * @return T */
function contra2($f, $t) { throw new \Exception; }
/** @template T
 * @param callable(T): void $f
 * @return callable(T): void */
function contra3($f) { return $f; }
/** @template T
 * @param T|null $t
 * @return T */
function nn($t) { throw new \Exception; }
/** @template T
 * @param T|array<T> $t
 * @return T */
function wrapped($t) { throw new \Exception; }
/** @template T of \Countable
 * @param T $t
 * @return T */
function cnt($t) { return $t; }
/** @template T of object
 * @param class-string<T> $t
 * @return T */
function make($t) { throw new \Exception; }
/** @template T of int|string
 * @param T $t
 * @return Box<T> */
function key($t) { throw new \Exception; }
/** @template T of int
 * @param T $t
 * @return Box<T> */
function int_($t) { throw new \Exception; }
/** @template T
 * @param array{a: T, b?: int} $t
 * @return T */
function shape($t) { throw new \Exception; }
/** @template T
 * @param object{a: T} $t
 * @return T */
function oshape($t) { throw new \Exception; }
/** @template T
 * @template U
 * @param callable(T, U): T $f
 * @param T $i
 * @param list<U> $xs
 * @return T */
function fold($f, $i, $xs) { throw new \Exception; }
/** @template T
 * @template U
 * @param T $t
 * @param callable(T): U $f
 * @return U */
function pipe($t, $f) { throw new \Exception; }

function t1(int $i, ?string $s, mixed $m, $im, int|string $is, \ArrayObject $ao, object $o, string $str): void {
    either(1, 'a');
    either($i, $s);
    either(1, $m);
    either(1, $im);
    box(1);
    box('a');
    box([1, 2]);
    box(['a' => 1]);
    box(null);
    box(true);
    box($s);
    box($m);
    box($im);
    box(new Box(1));
    new Box(new Box(1));
    new Box([]);
    new Box([1, 'a' => new Box(2)]);
    put(new Box(1), 'a');
    both(new Box(1), new Box('a'));
    both(new Box(1), new Box(2));
    contra(function (int $i): void {});
    contra2(function (int $i): void {}, 5);
    contra2(function (int $i): void {}, 'a');
    contra3(function (int $i): void {});
    contra(fn ($x) => 1);
    nn(null);
    nn($s);
    nn($m);
    wrapped([1, 2]);
    wrapped(1);
    wrapped(['a' => [1]]);
    wrapped(rand(0, 1) ? 1 : ['x']);
    cnt($ao);
    cnt($o);
    cnt($m);
    make($str);
    make('Foo');
    key(1);
    key('a');
    key($is);
    int_(1);
    shape(['a' => 1]);
    shape(['a' => 1, 'b' => 2]);
    fold(fn ($c, $x) => $c . $x, '', [1, 2]);
    fold(fn ($c, $x) => $x, null, [1, 2]);
    pipe(1, fn ($x) => [$x]);
    (new Box(1))->map(strval(...));
    (new Box('a'))->map('strlen');
    new Co(1);
    new Contra();
    new Coll();
    new Coll([]);
    new Coll([1, 2]);
    new Coll(['a' => 1]);
    new Coll(null);
    new Coll($m);
    (new Coll([1, 2]))->concat(['a' => 'b']);
    (new Coll())->concat(['a' => 'b']);
    (new Coll([1, 2]))->concat($im);
    new Def();
    new Def($o);
    new Def($ao);
    new \ArrayObject();
    new \ArrayObject([]);
    new \ArrayObject([1]);
    new \ArrayObject(['a' => 1]);
    new \ArrayIterator();
    new \ArrayIterator([]);
    new \SplObjectStorage();
    new \WeakMap();
    new \SplQueue();
    new \SplFixedArray(3);
}
