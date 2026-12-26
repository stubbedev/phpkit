<?php

namespace ReplacedEach;

/** @param callable(): string $f */
function none(callable $f, string $s): ?string { return preg_replace_callback_array(['/a/' => $f], $s); }
/** @param \Closure(): string $f */
function noneClosure(\Closure $f, string $s): ?string { return preg_replace_callback_array(['/a/' => $f], $s); }
function arrow(string $s): ?string { return preg_replace_callback_array(['/a/' => fn(): string => 'b'], $s); }
/** @param callable(array<string>): string $f */
function whole(callable $f, string $s): ?string { return preg_replace_callback_array(['/a/' => $f], $s); }
/** @param callable(array<array-key, string>): string $f */
function keyed(callable $f, string $s): ?string { return preg_replace_callback_array(['/a/' => $f], $s); }
/** @param callable(): string $f */
function single(callable $f, string $s): ?string { return preg_replace_callback('/a/', $f, $s); }
/** @param callable(): string $f
 * @param callable(array<string>): string $g */
function both(callable $f, callable $g, string $s): ?string { return preg_replace_callback_array(['/a/' => $g, '/b/' => $f], $s); }
/** @param array<string, callable(): string> $fs */
function given(array $fs, string $s): ?string { return preg_replace_callback_array($fs, $s); }
/** @param array<string, callable(array<string>): string> $fs */
function givenWhole(array $fs, string $s): ?string { return preg_replace_callback_array($fs, $s); }
function named(string $s): ?string { return preg_replace_callback_array(['/a/' => 'phpversion'], $s); }
/** @param callable(): int $f */
function other(callable $f, string $s): ?string { return preg_replace_callback_array(['/a/' => $f], $s); }
/** @param array<string, callable> $fs */
function unsigned(array $fs, string $s): ?string { return preg_replace_callback_array($fs, $s); }
/** @param array<string, callable(string, int): bool> $fs */
function takesEach(array $fs): bool { return $fs['a']('a', 1); }
/** @param callable(string): bool $f */
function x1(callable $f): bool { return takesEach(['a' => $f]); }
/** @param array<string, callable(string): bool> $fs */
function x2(array $fs): bool { return takesEach($fs); }
/** @param array<string, callable(string): int> $fs */
function x3(array $fs): bool { return takesEach($fs); }
