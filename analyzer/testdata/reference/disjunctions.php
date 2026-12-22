<?php
namespace Disjunctions;
use function PHPStan\dumpType;
if ($logger) { dumpType($logger); } else { dumpType($logger); }
if ($l2 || $c2) { dumpType($l2); dumpType($c2); }
function x(mixed $l, mixed $c): void { if ($l || $c) { dumpType($l); dumpType($c); if ($l) { dumpType($l); } } }
function y(bool $z): void { if ($z) { $l = z(); $c = z(); }  if ($l || $c) { dumpType($l); dumpType($c); if ($l) { dumpType($l); } } }
function z(): mixed { return 1; }
