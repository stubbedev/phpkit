<?php
declare(strict_types=1);
namespace ImplicitWrites;
/** @implements \ArrayAccess<string,int> @implements \IteratorAggregate<int,int> */
final class B implements \ArrayAccess, \IteratorAggregate, \Countable, \JsonSerializable {
    public int $n = 0;
    public int $h { get { $this->n++; return 1; } set { $this->n++; } }
    public function __toString(): string { $this->n++; return 'b'; }
    public function __get(string $k): int { $this->n++; return 1; }
    public function __set(string $k, int $v): void { $this->n++; }
    public function __isset(string $k): bool { $this->n++; return true; }
    public function __unset(string $k): void { $this->n++; }
    public function __invoke(): int { $this->n++; return 1; }
    public function __clone() { }
    public function offsetGet(mixed $o): int { $this->n++; return 1; }
    public function offsetSet(mixed $o, mixed $v): void { $this->n++; }
    public function offsetExists(mixed $o): bool { $this->n++; return true; }
    public function offsetUnset(mixed $o): void { $this->n++; }
    public function count(): int { $this->n++; return 1; }
    public function jsonSerialize(): int { $this->n++; return 1; }
    public function getIterator(): \ArrayIterator { $this->n++; return new \ArrayIterator([1]); }
    public function __serialize(): array { $this->n++; return []; }
    public function change(): void { $this->n++; }
}
final class It implements \Iterator {
    public function __construct(public B $b) {}
    public function current(): int { return 1; }
    public function key(): int { return 1; }
    public function next(): void { $this->b->n++; }
    public function rewind(): void { $this->b->n = 7; }
    public function valid(): bool { return false; }
}
function takes(string $s): void {}
function gen(B $b): \Generator { $b->n++; yield 1; }
function show(bool $b, string $w): void { echo $w, ' ', var_export($b, true), "\n"; }
function run(): void {
    $b = new B(); $it = new It($b);
    $b->n = 1; $q = "$b"; show($b->n === 1, 'interpolated');
    $b->n = 1; $q = (string) $b; show($b->n === 1, 'cast');
    $b->n = 1; $q = 'a' . $b; show($b->n === 1, 'concat');
    $b->n = 1; $s = 'a'; $s .= $b; show($b->n === 1, 'concat assign');
    $b->n = 1; echo $b; show($b->n === 1, 'echo');
    $b->n = 1; print $b; show($b->n === 1, 'print');
    $b->n = 1; $q = $b == 'b'; show($b->n === 1, 'compare');
    $b->n = 1; $q = $b < 'c'; show($b->n === 1, 'less');
    $b->n = 1; $q = $b <=> 'c'; show($b->n === 1, 'spaceship');
    $b->n = 1; switch ($b) { case 'x': break; } show($b->n === 1, 'switch');
    $b->n = 1; $q = strlen(strval($b)); show($b->n === 1, 'strval');
    $b->n = 1; $q = sprintf('%s', $b); show($b->n === 1, 'sprintf');
    $b->n = 1; $q = implode(',', [$b]); show($b->n === 1, 'implode');
    $b->n = 1; $q = in_array('q', [$b]); show($b->n === 1, 'in_array');
    $b->n = 1; $q = $b->zz; show($b->n === 1, '__get');
    $b->n = 1; $b->zz = 2; show($b->n === 1, '__set');
    $b->n = 1; $b->zz += 2; show($b->n === 1, '__get __set');
    $b->n = 1; $b->zz++; show($b->n === 1, '__set ++');
    $b->n = 1; $q = isset($b->zz); show($b->n === 1, '__isset');
    $b->n = 1; $q = empty($b->zz); show($b->n === 1, 'empty __isset');
    $b->n = 1; $q = $b->zz ?? 1; show($b->n === 1, '?? __isset');
    $b->n = 1; unset($b->zz); show($b->n === 1, '__unset');
    $b->n = 1; $b(); show($b->n === 1, '__invoke');
    $b->n = 1; $q = $b->h; show($b->n === 1, 'get hook');
    $b->n = 1; $b->h = 3; show($b->n === 1, 'set hook');
    $b->n = 1; $q = $b['a']; show($b->n === 1, 'offsetGet');
    $b->n = 1; $b['a'] = 1; show($b->n === 1, 'offsetSet');
    $b->n = 1; $b['a'] += 1; show($b->n === 1, 'offsetGet offsetSet');
    $b->n = 1; $q = isset($b['a']); show($b->n === 1, 'offsetExists');
    $b->n = 1; unset($b['a']); show($b->n === 1, 'offsetUnset');
    $b->n = 1; ['a' => $q] = $b; show($b->n === 1, 'destructured');
    $b->n = 1; $q = count($b); show($b->n === 1, 'count');
    $b->n = 1; $q = json_encode($b); show($b->n === 1, 'json_encode');
    $b->n = 1; $q = json_encode(['a' => $b]); show($b->n === 1, 'json_encode in array');
    $b->n = 1; $q = json_encode($it); show($b->n === 1, 'json_encode in object');
    $b->n = 1; $q = serialize($b); show($b->n === 1, 'serialize');
    $b->n = 1; foreach ($b as $q) {} show($b->n === 1, 'foreach aggregate');
    $b->n = 1; foreach ($it as $q) {} show($b->n === 1, 'foreach iterator');
    $b->n = 1; $q = [...$b]; show($b->n === 1, 'spread');
    $b->n = 1; $q = max(...$b); show($b->n === 1, 'spread argument');
    $b->n = 1; $q = iterator_to_array($b); show($b->n === 1, 'iterator_to_array');
    $b->n = 1; $q = iterator_to_array(gen($b)); show($b->n === 1, 'iterator_to_array generator');
    $b->n = 1; [$b, 'change'](); show($b->n === 1, 'array callable');
    $b->n = 1; call_user_func([$b, 'change']); show($b->n === 1, 'call_user_func');
    $k = 'n'; $b->n = 1; $b->{$k} = 5; show($b->n === 1, 'computed name');
    $b->n = 1; $b->change(); show($b->n === 1, 'method');
    $b->n = 1; $q = match (true) { $b == 'b' => 1, default => 2 }; show($b->n === 1, 'match');
    $b->n = 1; if ("$b" === 'b') { show($b->n === 1, 'condition'); }
    $b->n = 1; $q = array_sum([1, 2]); show($b->n === 1, 'KEPT array_sum');
}
class S { public static int $m = 0;
  public static function go(): void { self::$m = 1; static::$m = 5; show(self::$m === 1, 'static after self');
   static::$m = 1; self::$m = 5; show(static::$m === 1, 'self after static'); S::$m = 5; self::$m = 1; S::$m = 3;  show(self::$m === 1, 'named'); }
}
class U { /** @var array<string,int> */ public static array $l = [];
 /** @return 1|2|3 */ public static function go(): int { self::$l = ['a' => 1]; static::$l['a'] = 2; show(self::$l['a'] === 1, 'item'); S::$m = 1; static::$l = []; show(self::$l === ['a' => 1], 'whole'); return S::$m; } 
 /** @return 1|2 */ public static function j(): int { self::$m = 1; static::$m = 2; return self::$m; } public static int $m = 0;
}
