<?php
namespace Shapeconditions;
use function PHPStan\dumpType;
/** @param array{a?: string, b: int}|false $s */
function f($s): void { if ('.' !== $s['a'] || 1 !== $s['b']) { dumpType($s); } dumpType($s); }
/** @param array{a: string, b: int}|false $s */
function g($s): void { if ('.' !== $s['a'] || 1 !== $s['b']) { dumpType($s); } dumpType($s); }
/** @param array{a: string, b: int}|false $s */
function h($s): void { if ('.' !== $s['a']) { dumpType($s); } dumpType($s); }
/** @param array{a: string, b: int}|false $s */
function i($s, bool $b): void { if ('.' === $s['a'] && $b) { return; } dumpType($s); }
/** @param array{a: string, b: int}|false $s */
function j($s, bool $b): void { if ($s['a'] || $s['b']) { dumpType($s); } dumpType($s); }
