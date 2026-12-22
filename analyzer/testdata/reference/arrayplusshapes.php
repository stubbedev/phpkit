<?php
namespace Arrayplusshapes;
use function PHPStan\dumpType;
class A { public int $a = 1; private string $b = ''; protected ?A $c = null; function f(): void { dumpType(get_object_vars($this)); dumpType(['n' => 1] + get_object_vars($this)); } }
function f(A $a, object $o): void { dumpType(get_object_vars($a)); dumpType(get_object_vars($o)); dumpType(get_class_vars('Arrayplusshapes\A')); dumpType(['n' => 1] + get_object_vars($o)); }
/** @param array<string, int> $s
 * @param array<int, int> $i
 * @param array{a: int, b?: string} $sh */
function g($s, $i, array $a, $sh): void { dumpType(['n' => 1] + $s); dumpType(['n' => 1] + $a); dumpType($s + $i); dumpType([1] + $s); dumpType($sh + $s); dumpType($s + $sh); dumpType($a + $sh); }
