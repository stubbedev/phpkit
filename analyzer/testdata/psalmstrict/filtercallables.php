<?php

namespace FilterCallables;

/** @param \Iterator<int, string> $i
 * @return \CallbackFilterIterator<int, string, \Iterator<int, string>> */
function named(\Iterator $i): \CallbackFilterIterator { return new \CallbackFilterIterator($i, 'is_string'); }
/** @param \Iterator<int, string> $i
 * @return \CallbackFilterIterator<int, string, \Iterator<int, string>> */
function firstClass(\Iterator $i): \CallbackFilterIterator { return new \CallbackFilterIterator($i, is_string(...)); }
/** @param \Iterator<int, string> $i
 * @param callable(string): bool $f
 * @return \CallbackFilterIterator<int, string, \Iterator<int, string>> */
function short(\Iterator $i, callable $f): \CallbackFilterIterator { return new \CallbackFilterIterator($i, $f); }
/** @param \Iterator<int, string> $i
 * @param callable(string, int): bool $f
 * @return \CallbackFilterIterator<int, string, \Iterator<int, string>> */
function pair(\Iterator $i, callable $f): \CallbackFilterIterator { return new \CallbackFilterIterator($i, $f); }
/** @param \RecursiveIterator<int, string> $i
 * @param callable(string): bool $f
 * @return \RecursiveCallbackFilterIterator<int, string, \RecursiveIterator<int, string>> */
function recursive(\RecursiveIterator $i, callable $f): \RecursiveCallbackFilterIterator { return new \RecursiveCallbackFilterIterator($i, $f); }
/** @param \RecursiveIterator<int, string> $i
 * @return \RecursiveCallbackFilterIterator<int, string, \RecursiveIterator<int, string>> */
function recursiveNamed(\RecursiveIterator $i): \RecursiveCallbackFilterIterator { return new \RecursiveCallbackFilterIterator($i, 'is_string'); }

/** @param \Iterator<int, string> $i
 * @param \Closure(string): bool $f
 * @return \CallbackFilterIterator<int, string, \Iterator<int, string>> */
function closure(\Iterator $i, \Closure $f): \CallbackFilterIterator { return new \CallbackFilterIterator($i, $f); }
/** @param \Iterator<int, string> $i
 * @return \CallbackFilterIterator<int, string, \Iterator<int, string>> */
function arrow(\Iterator $i): \CallbackFilterIterator { return new \CallbackFilterIterator($i, fn(string $s): bool => $s !== ''); }
/** @param \Iterator<int, string> $i
 * @param callable(string, int, \Iterator<int, string>): bool $f
 * @return \CallbackFilterIterator<int, string, \Iterator<int, string>> */
function whole(\Iterator $i, callable $f): \CallbackFilterIterator { return new \CallbackFilterIterator($i, $f); }

/** @param callable(): string $f */
function cached(callable $f): mixed { return apcu_entry('a', $f); }
function cachedNamed(): mixed { return apcu_entry('a', 'phpversion'); }
function cachedTime(): mixed { return apcu_entry('a', 'time'); }
