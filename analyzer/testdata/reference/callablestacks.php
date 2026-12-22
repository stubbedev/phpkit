<?php
namespace Callablestacks;
/** @template H */
class Stack {
  /** @param (callable&H)|null $h */
  function __construct(private $h = null) {}
  /** @param callable(callable&H): (callable&H) $m */
  function push(callable $m): void {}
  /** @param H&\Countable $m */
  function count($m): void {}
}
/** @return callable((callable(int): string)): (callable(int): string) */
function mid(): callable { return fn ($h) => $h; }
/** @return callable(int): string */
function handler(): callable { return strval(...); }
function run(?callable $h): void {
  $s = new Stack($h ?: handler());
  $s->push(mid());
  $s->push(1);
  $s->count(new \ArrayObject());
  $s->count(new \stdClass());
}

/** @param Stack<mixed> $a
 *  @param Stack<int> $b */
function run2(Stack $x, $a, $b, callable $c): void { $x->push(mid()); $a->push(mid()); $b->push(mid()); (new Stack())->push(mid()); (new Stack($c))->push(mid()); (new Stack(handler()))->push(mid()); }
/** @template H */
class Stack2 {
  /** @param (callable(int): string)|null $h */
  function __construct(private $h = null) {}
  /** @param callable(callable&H): (callable&H) $m */
  function push(callable $m): void {}
  static function make(): self { $s = new self(handler()); $s->push(mid()); return $s; }
}
