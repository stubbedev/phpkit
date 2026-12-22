<?php
namespace VarTagNativeIterables;
/** @param array<int,string> $d */
function g(int $i, array $d): void {
 /** @var iterable<string> $a */ $a = new \ArrayObject([$i]);
 /** @var \ArrayObject<int, string> $a */ $a = new \ArrayObject([$i]);
 $ao = new \ArrayObject([$i]);
 /** @var iterable<string> $a */ $a = $ao;
 /** @var \ArrayObject<int, string> $a */ $a = $ao;
 $ii = new \ArrayIterator([1]);
 /** @var \Iterator<string> $a */ $a = $ii;
 /** @var \ArrayIterator<int, string> $a */ $a = $ii;
 /** @var \Traversable<int, int> $a */ $a = $ii;
 /** @var iterable $a */ $a = $ii;
}
class Coll implements \IteratorAggregate { function getIterator(): \Iterator { return new \ArrayIterator([]); } }
class Sub extends Coll {} class Oth implements \IteratorAggregate { function getIterator(): \Iterator { return new \ArrayIterator([]); } }
function h(Coll $c): void {
 /** @var Sub $a */ $a = $c;
 /** @var Oth $a */ $a = $c;
 /** @var iterable<int> $a */ $a = $c;
 /** @var \Traversable $a */ $a = $c;
 /** @var \Traversable $a */ $a = new Sub;
 /** @var Coll $a */ $a = new Sub;
 /** @var Oth $a */ $a = new Sub;
 /** @var array $a */ $a = new Sub;
 /** @var object $a */ $a = new Sub;
}
