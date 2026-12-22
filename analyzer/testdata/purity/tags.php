<?php

namespace App\Tags;

function nothing(int $a): void { $b = $a; }
function empty_(): void { }
function calls(string $s): void { strlen($s); }
function noargs(): void { pi(); }
function returnsOnly(): void { return; }
function byRef(int &$a): void { $b = 1; }
/** @phpstan-pure */
function clean(): int { return 1; }
function callsClean(): void { clean(); }
function callsNew(): void { new \stdClass(); }
function divides(int $a): void { $b = 1 / $a; }
function assigns(object $o): void { $o->a = 1; }
function dumps(int $a): void { \PHPStan\dumpType($a); }
function loops(array $a): void { foreach ($a as $b) { $c = $b; } }
function closes(): void { $f = function () { echo 1; }; }
function unsets(int $a): void { unset($a); }
function reads(\stdClass $a): void { $b = $a->x; }
function readsArray(\ArrayAccess $a): void { $b = $a['x']; }
/** @phpstan-assert int $a */
function asserts(mixed $a): void { $b = $a; }
function ternaries(int $a): void { $b = $a ? 1 : 2; match (true) { default => 1 }; }
/** @phpstan-impure */
function impureNothing(): int { return 1; }
/** @phpstan-impure */
function impureEcho(): int { echo 1; return 1; }
/** @phpstan-impure */
function impureVoid(int $a): void { $b = $a; }
/** @phpstan-impure */
function impureEmpty(): void {}
/** @phpstan-impure */
function impureThrows(): int { throw new \Exception(); }
/** @phpstan-impure */
function impureCallsClean(): int { return clean(); }
/** @phpstan-impure */
function impureLen(string $s): int { return strlen($s); }
/** @phpstan-pure */
function pureVoid(): void { }
/** @phpstan-pure
 * @throws \Exception */
function pureThrows(int $a): void { if ($a) { throw new \Exception(); } }
/** @phpstan-pure
 * @throws void */
function pureThrowsVoid(int $a): void { }
/** @phpstan-pure */
function pureRef(int &$a, array &$b): int { return $a; }
/** @phpstan-pure
 * @phpstan-assert int $a */
function pureAsserts(mixed $a): void { if (!is_int($a)) { throw new \Exception(); } }
/** @pure-unless-callable-is-impure $f */
function maybeCall(callable $f, callable $g, array $l): int { $f(); array_map($f, $l); echo 1; $g(); return 1; }
/** @pure-unless-callable-is-impure $f
 * @param pure-callable(): int $f */
function redundant(callable $f): int { return $f(); }
/** @pure-unless-callable-is-impure $f
 * @param pure-Closure(): int $f */
function redundantClosure(\Closure $f): int { return $f(); }
/** @pure-unless-parameter-passed $a */
function passedRequired(int &$a): int { return $a; }
/** @pure-unless-parameter-passed $a */
function passedValue(int $a = 1): int { return $a; }
/** @pure-unless-parameter-passed $a */
function passedRequiredValue(int $a): int { return $a; }
/** @pure-unless-parameter-passed $a */
function passedFine(?int &$a = null): int { $a = 1; return 1; }

abstract class A
{
    private int $x = 1;
    public static int $y = 1;
    /** @phpstan-pure */
    public function __construct() { $this->x = 1; }
    private function voidPrivate(int $a): void { $b = $a; }
    public function voidPublic(int $a): void { $b = $a; }
    private function voidWrites(): void { $this->x = 1; }
    private function voidReads(): void { $a = $this->x; }
    private function voidStatic(): void { $a = self::$y; }
    /** @phpstan-impure */
    public function impureOpen(): int { return 1; }
    /** @phpstan-impure */
    final public function impureFinal(): int { return 1; }
    /** @phpstan-impure */
    final public function impureWrites(): int { $this->x = 1; return $this->x; }
    /** @phpstan-pure */
    public function pureVoid(): void {}
    /** @phpstan-pure */
    abstract public function pureAbstract(): void;
    /** @phpstan-pure */
    public function pureRef(int &$a): int { return 1; }
    /** @pure-unless-parameter-passed $a */
    public function passed(int $a): int { return $a; }
    /** @pure-unless-callable-is-impure $f
     * @param pure-callable(): int $f */
    public function redundant(callable $f): int { return $f(); }
}

final class B
{
    private int $x;
    /** @phpstan-impure */
    public function __construct() { $this->x = 1; }
    /** @phpstan-impure */
    public function read(): int { return $this->x; }
}

/** @phpstan-all-methods-pure */
final class C
{
    public int $x = 1;
    public function __construct() { echo 1; $this->x = 1; }
    public function read(): int { echo 1; return $this->x; }
    public function void(): void { echo 1; }
}

/** @phpstan-all-methods-impure */
final class D
{
    public function read(): int { return 1; }
    public function void(): void { }
}

interface I { /** @phpstan-pure */ public function inherited(): int; }
final class E implements I { public function inherited(): int { echo 1; return 1; } }

/** @phpstan-pure */
class F
{
    public int $x = 1;
    /** @phpstan-pure */
    public function __construct() {
        $this->x = 1; $this->nested()->x = 2; [$this->x] = [1]; $f = function () { $this->x = 3; };
    }
    /** @phpstan-pure */
    public function nested(): self { return $this; }
}
