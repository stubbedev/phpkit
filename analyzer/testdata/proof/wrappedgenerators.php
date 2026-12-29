<?php
namespace WrappedGenerators;
/** @return \Generator<int, int> */
function gen(): \Generator { yield 1; yield 2; }
function i1(): void { $g = gen(); $i = new \IteratorIterator($g); foreach ($i as $x) { echo $x; } foreach ($g as $x) { echo $x; } }
function i2(): void { $g = gen(); $i = new \NoRewindIterator($g); foreach ($i as $x) { echo $x; } foreach ($g as $x) { echo $x; } }
function i3(): void { $g = gen(); foreach (new \LimitIterator($g, 0, 1) as $x) { echo $x; } foreach ($g as $x) { echo $x; } }
function i4(): void { $g = gen(); $i = new \IteratorIterator($g); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function i5(): void { $g = gen(); $i = new \CallbackFilterIterator($g, fn() => true); foreach ($i as $x) { echo $x; } foreach ($g as $x) { echo $x; } }
function i6(): void { $g = gen(); $i = new \AppendIterator(); $i->append($g); foreach ($i as $x) { echo $x; } foreach ($g as $x) { echo $x; } }
function once(): void { $g = gen(); foreach (new \IteratorIterator($g) as $x) { echo $x; } }
function each(): void { foreach ([1, 2] as $n) { foreach (new \LimitIterator(gen(), 0, $n) as $x) { echo $x; } } }
