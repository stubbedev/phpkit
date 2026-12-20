<?php
namespace App\NonLiteralLoops;
/** @param array{a: int} $a */
function forOnce(array $a): void { for ($i = 5; $i < 6; $i++) { echo $a[$i]; } }
/** @param array{a: int} $a */
function reassignedInLoop(array $a, bool $b): void { $k = 'x'; while ($b) { echo $a[$k]; $k = 'a'; } }
/** @param array{a: int} $a */
function doWhile(array $a, bool $b): void { $k = 'x'; do { echo $a[$k]; $k = 'a'; } while ($b); }
/** @param array{a: int} $a */
function afterLoop(array $a, bool $b): void { $k = 'a'; while ($b) { $k = 'x'; } echo $a[$k]; }
/** @param array{a: int} $a */
function inForeach(array $a, array $rows): void { foreach ($rows as $r) { $k = 'x'; echo $a[$k]; } }
/** @param array{a: int} $a */
function switched(array $a, int $n): void { switch ($n) { case 1: $k = 'x'; break; default: $k = 'y'; } echo $a[$k]; }
/** @param array{a: int} $a */
function ternary(array $a, bool $b): void { $k = $b ? 'x' : 'a'; echo $a[$k]; }
/** @param array{a: int} $a */
function matched(array $a, int $n): void { $k = match ($n) { 1 => 'x', default => 'y' }; echo $a[$k]; }
/** @param array{a: int} $a */
function viaRef(array $a): void { $k = 'x'; $r = &$k; $r = 'a'; echo $a[$k]; }
/** @param array{a: int} $a */
function viaRefCall(array $a): void { $k = 'x'; change($k); echo $a[$k]; }
function change(string &$s): void { $s = 'a'; }
/** @param array{a: int} $a */
function viaClosureRef(array $a): void { $k = 'x'; $f = function () use (&$k): void { $k = 'a'; }; $f(); echo $a[$k]; }
/** @param array{a: int} $a */
function incremented(array $a): void { $i = 0; $i++; echo $a[$i]; $s = 'a'; $s++; echo $a[$s]; }
/** @param array{a: int} $a */
function casted(array $a): void { $k = (string) 1; echo $a[$k]; $f = 1.0; echo $a[$f]; $b = true; echo $a[$b]; $n = null; echo $a[$n]; }
/** @param array{a: int} $a */
function fromFunction(array $a): void { $k = strtolower('X'); echo $a[$k]; $l = sprintf('%s', 'x'); echo $a[$l]; }
/** @param array{a: int} $a */
function extracted(array $a): void { $k = 'x'; extract(['k' => 'a']); echo $a[$k]; }
/** @param array{a: int} $a */
function varVar(array $a): void { $k = 'x'; $n = 'k'; $$n = 'a'; echo $a[$k]; }
/** @param array{a: int} $a */
function included(array $a): void { $k = 'x'; include 'f.php'; echo $a[$k]; }
/** @param array{a: int} $a */
function propertyOffset(array $a, Holder $h): void { echo $a[$h->k]; echo $a[Holder::K]; }
final class Holder { public string $k = 'x'; public const K = 'x'; }
/** @param array{a: int} $a */
function readonlyProp(array $a, RO $h): void { echo $a[$h->k]; }
final class RO { public function __construct(public readonly string $k = 'x') {} }
/** @param array{a: int} $a */
function tryCatch(array $a): void { $k = 'a'; try { $k = 'x'; maybe(); $k = 'a'; } catch (\Exception $e) { echo $a[$k]; } }
function maybe(): void { if (rand(0, 1)) { throw new \Exception(); } }
/** @param array{a: int} $a */
function unionWithNonLiteral(array $a, string $s, bool $b): void { $k = $b ? 'x' : $s; echo $a[$k]; }
/** @param array{a: int} $a */
function extractedOptional(array $a, bool $b): void { $k = 'x'; extract($b ? ['k' => 'a'] : ['j' => 1]); echo $a[$k]; }
/** @param array{a: int} $a */
function extractedUnknown(array $a, array $vars): void { $k = 'x'; extract($vars); echo $a[$k]; }
/** @param array{a: int} $a */
function varVarUnknown(array $a, string $n): void { $k = 'x'; ${$n} = 'a'; echo $a[$k]; }
/**
 * @param array{a: int} $a
 * @param 'k'|'l' $n
 */
function varVarUnion(array $a, string $n): void { $k = 'x'; $$n = 'a'; echo $a[$k]; }
/** @param array{a: int} $a */
function varVarDefines(array $a): void { $n = 'k'; $$n = 'x'; echo $a[$k]; }
function extractedConstantDefines(): void { extract(['k' => 1]); echo $k; echo $zz; }
