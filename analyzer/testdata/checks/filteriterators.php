<?php
namespace FilterIterators;
/** @param \Iterator<string, int> $it */
function a(\Iterator $it): void { foreach (new \CallbackFilterIterator($it, fn(int $x): bool => $x > 0) as $k => $x) { echo $k, $x; } }
/** @param \Iterator<string, int> $it */
function b(\Iterator $it): void { foreach (new \CallbackFilterIterator($it, 'is_int') as $x) { echo $x; } }
/** @param \Iterator<string, int> $it */
function c(\Iterator $it): void { foreach (new \CallbackFilterIterator($it, fn(int $x, string $k, \Iterator $i): bool => $x > 0) as $x) { echo $x; } }
function d(): void { foreach (new \CallbackFilterIterator(new \ArrayIterator([1, 2]), fn(int $x): bool => $x > 0) as $x) { echo $x; } }
/** @param \RecursiveIterator<string, int> $it */
function e(\RecursiveIterator $it): void { foreach (new \RecursiveCallbackFilterIterator($it, fn(int $x): bool => $x > 0) as $x) { echo $x; } }
/** @param \Iterator<string, int> $it
 * @return \RegexIterator<string, int, \Iterator<string, int>> */
function f(\Iterator $it): \RegexIterator { return new \RegexIterator($it, '/x/'); }
/** @param \Iterator<string, int> $it
 * @return \Iterator<string, string> */
function g(\Iterator $it): \Iterator { return new \CallbackFilterIterator($it, fn(int $x): bool => true); }
/** @param list<int> $over */
function h(string $directory, array $over): \Iterator { $it = new \RecursiveIteratorIterator(new \RecursiveDirectoryIterator($directory)); foreach ($over as $n) { $it = new \CallbackFilterIterator($it, static fn(): bool => $n > 1); } return $it; }
