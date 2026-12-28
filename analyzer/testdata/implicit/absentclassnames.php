<?php
namespace Implicit\Absentclassnames;
class Node {}
class Leaf extends Node {}
function takes(string $s, int $i): void {}
/** @param list<Leaf> $leaves */
function reached(array $leaves, Node $n, mixed $any): void {
    foreach ($leaves as $leaf) {
        if (!$leaf instanceof Leaf) { takes(\sprintf('%s', $leaf::class), 1); }
    }
    if ($n instanceof Leaf) { takes($n::class, 1); }
    takes('a', $n::class);
    if (\is_object($any)) { takes($any::class, 1); }
    takes('a', $any);
}
