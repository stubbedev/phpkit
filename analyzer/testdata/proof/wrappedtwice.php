<?php
namespace WrappedTwice;
/** @return \Generator<int, int> */
function gen(): \Generator { yield 1; yield 2; }
function a(): void { $i = new \IteratorIterator(gen()); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function b(): void { $i = new \LimitIterator(gen(), 0, 5); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function c(): void { $i = new \CallbackFilterIterator(gen(), fn(int $x): bool => $x > 0); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function d(): void { $i = new \IteratorIterator(new \IteratorIterator(gen())); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function e(): void { $i = new \CachingIterator(gen()); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function f(): void { $i = new \NoRewindIterator(gen()); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function g(): void { $i = new \IteratorIterator(new \NoRewindIterator(gen())); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function h(): void { $i = new \IteratorIterator(new \ArrayIterator([1, 2])); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }
function i(): void { $i = new \LimitIterator(new \ArrayIterator([1, 2]), 0, 1); foreach ($i as $x) { echo $x; } echo count(iterator_to_array($i)); }
function j(): void { $i = new \IteratorIterator(gen()); foreach ($i as $x) { echo $x; } }
/** @extends \IteratorIterator<int, int, \ArrayIterator<int, int>> */
class Own extends \IteratorIterator {}
function k(): void { $i = new Own(new \ArrayIterator([1, 2])); foreach ($i as $x) { echo $x; } foreach ($i as $x) { echo $x; } }

