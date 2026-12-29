<?php
namespace BoundsOfBounds;
/** @template K
 * @template V
 * @template I of \Iterator<K, V> */
class Own { /** @param I $i */ public function add(\Iterator $i): void {} }
/** @param \Generator<int, int> $g
 * @param \ArrayIterator<int, string> $a */
function f(\Generator $g, \ArrayIterator $a): void { $o = new Own(); $o->add($g); $p = new \AppendIterator(); $p->append($a); $p->append($g); }
