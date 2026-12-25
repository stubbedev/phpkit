<?php
namespace PassedResources;
/** @param resource $h */
function shut($h): void { fclose($h); }
/** @param resource $h */
function a($h): void { array_map('fclose', [$h]); fwrite($h, 'x'); }
/** @param resource $h */
function b($h): void { array_map('PassedResources\shut', [$h]); fwrite($h, 'x'); }
/** @param resource $h */
function c($h): void { array_map(fclose(...), [$h]); fwrite($h, 'x'); }
/** @param resource $h */
function d($h): void { array_map(function ($i) { fclose($i); }, [$h]); fwrite($h, 'x'); }
/** @param resource $h */
function e($h): void { array_map(function ($i) { return get_resource_type($i); }, [$h]); fwrite($h, 'x'); }
/** @param resource $h */
function f($h): void { $all = [$h]; array_walk($all, 'fclose'); fwrite($h, 'x'); }
/** @param resource $h */
function g($h): void { (function ($i) { fclose($i); })($h); fwrite($h, 'x'); }
/** @param resource $h */
function h($h): void { $f = 'fclose'; $f($h); fwrite($h, 'x'); }
/** @param resource $h */
function i($h): void { $f = fclose(...); $f($h); fwrite($h, 'x'); }
/** @param resource $h */
function j($h): void { try { throw new \Exception(); } catch (\Exception) { shut($h); } fwrite($h, 'x'); }
/** @param resource $h
 *  @param \Closure(resource): void $f */
function k($h, \Closure $f): void { $f($h); fwrite($h, 'x'); }
final class S { /** @param resource $h */ public static function shut($h): void { fclose($h); } /** @param resource $h */ public function own($h): void { fclose($h); } }
/** @param resource $h */
function l($h): void { S::shut($h); fwrite($h, 'x'); }
/** @param resource $h */
function m($h): void { (new S)->own($h); fwrite($h, 'x'); }
/** @param resource $h */
function n($h): void { $s = new S; $s?->own($h); fwrite($h, 'x'); }
/** @param resource $h */
function o($h): void { [$a, $b] = [$h, 1]; fclose($a); fwrite($h, 'x'); }
/** @param resource $h */
function p($h): void { $a = clone (object) ['h' => $h]; fclose($a->h); fwrite($h, 'x'); }
/** @param resource $h
 *  @return \Generator<int, int> */
function q($h): \Generator { yield 1; fclose($h); yield 2; }
/** @param resource $h */
function r($h): void { foreach (q($h) as $_) {} fwrite($h, 'x'); }
/** @param resource $h */
function s($h): void { static $kept = null; $kept = $h; fclose($h); }
