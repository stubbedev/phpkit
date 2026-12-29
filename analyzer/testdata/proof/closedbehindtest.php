<?php
namespace ClosedBehindTest;
/** @param resource $h */
function a1($h): void { f1($h); fwrite($h, 'x'); }
function f1(mixed $h): void { fclose($h); }
/** @param resource $h */
function a2($h): void { f2($h); fwrite($h, 'x'); }
function f2(mixed $h): void { if (is_resource($h)) { fclose($h); } }
/** @param resource $h */
function a3($h): void { f3($h); fwrite($h, 'x'); }
/** @param resource|null $h */
function f3($h): void { if ($h !== null) { fclose($h); } }
/** @param resource $h */
function a4($h): void { f4($h); fwrite($h, 'x'); }
/** @param resource $h */
function f4($h): void { if (is_resource($h)) { fclose($h); } }
/** @param resource $h */
function a5($h): void { f5($h); fwrite($h, 'x'); }
function f5($h): void { if (!is_resource($h)) { return; } fclose($h); }
/** @param resource $h */
function reads($h): void { looks($h); fwrite($h, 'x'); }
function looks(mixed $h): bool { return is_resource($h) && fwrite($h, 'x') !== false; }
/** @param resource $h */
function opensAgain($h): void { fclose($h); $h = fopen('php://memory', 'r+'); if (is_resource($h)) { fwrite($h, 'x'); } }
