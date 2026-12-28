<?php

namespace Throws;

class Refused extends \RuntimeException {}

/** @throws Refused */
function refuses(): void { throw new Refused('no'); }

function plain(int $x): int { return $x + 1; }

function silent(): int { return strlen('x'); }

function catches(): void { try { refuses(); } catch (Refused) { } }

function catchesOther(): void { try { refuses(); } catch (\LogicException) { } }

function direct(bool $b): void { if ($b) { throw new \LogicException('b'); } refuses(); }

function undocumented(): int { return plain(1); }

function rethrows(): void { try { refuses(); } catch (Refused $e) { throw new \DomainException('x', 0, $e); } }

function overwrites(): int { try { refuses(); } finally { return 1; } }

function divides(int $a, int $b): int { return intdiv($a, $b); }

function lambdas(): void
{
    $throws = function (): void { throw new Refused('later'); };
    $short = fn(): int => throw new \LogicException('short');
}

function never(callable $c): void { $c(); }

trait Failing
{
    public function fail(): never { throw new self('trait'); }
}

final class First extends \Exception { use Failing; }

final class Second extends \Exception { use Failing; }

final class Third extends \Exception { use Failing; }

trait Unused
{
    public function idle(): void {}
}

function guarded(callable $c): void { try { $c(); } catch (\Throwable) { } }

function remainder(int $a, int $b): int { return $a % $b; }

function shifts(int $a, int $b): int { return $a << $b; }

function matches(int $a): int { return match ($a) { 1 => 2 }; }

function reads(object $o): mixed { return $o->any; }

function loads(string $class): object { return new $class(); }

function text(\Stringable $s): string { return "$s"; }

function wrong(string $s): int { return plain($s); }

interface Job
{
    /** @throws Refused */
    public function run(): void;

    public function idle(): void;
}

function runs(Job $job): void { $job->run(); }

function idles(Job $job): void { $job->idle(); }

/** @param positive-int $b */
function trusted(int $a, int $b): int { return $a % $b; }

/** @param positive-int $b */
function trustedShift(int $a, int $b): int { return $a << $b; }

/** @return int */
function promised($x) { return $x * 2; }

function big(int $a): int { return $a + 1; }

function bigOrFloat(int $a): int|float { return $a + 1; }

function text2(int $a, string $s, ?float $f): string { return "$a $s" . $f; }

/** @param string $x */
function guards($x): string { if (!is_string($x)) { throw new \InvalidArgumentException('x'); } return $x; }

function chooses(bool $b, int $i): string { if ($b && $i > 3) { $x = 'a'; } else { $x = 'b'; } return $b ? $x : 'c'; }

function falls(bool $b): int { if ($b) { return 1; } }

function byReference(int &$x): void { $x = 1; }

function throwsRefused(): never { throw new Refused('no', 1); }

function wrongCode(string $code): never { throw new Refused('no', $code); }

function matched(int $a): int { return match (true) { $a > 1 => 2, default => 3 }; }

function repeated(int $times): string { return str_repeat('x', $times); }

final class Loud
{
    public function __destruct() { throw new \LogicException('destroyed'); }

    /** @throws \OutOfBoundsException */
    public function __toString(): string { throw new \OutOfBoundsException('text'); }

    public string $hooked { get { throw new \LogicException('hook'); } }
}

function overwritten(Loud $l): void { $l = null; }

function converted(Loud $l): string { return 'a' . $l; }

function readsHook(Loud $l): string { return $l->hooked; }

function dropsUnknown(mixed $x): void { $x = null; }

function includesKnown(): void { include __DIR__ . '/included.php'; }

function includesUnknown(string $file): void { include $file; }


function throwing(int $n): int { if ($n < 0) { throw new \InvalidArgumentException('no'); } return $n; }

function catching(int $n): int { try { return throwing($n); } catch (\InvalidArgumentException) { return 0; } }

/** @param int $n */
function givesUntyped($n): int { return throwing($n); }

function givesTooFew(): int { return throwing(); }

if (PHP_VERSION_ID > 80000) { function sometimes(int $n): int { return $n; } }

function callsSometimes(): int { return sometimes(1); }

class NotATrait
{
    /** @throws Refused */
    public function refuse(): void { throw new Refused('class'); }
}

class UsesAClass
{
    use NotATrait { refuse as protected refuseHere; }

    public function calls(): void { $this->refuseHere(); }
}
