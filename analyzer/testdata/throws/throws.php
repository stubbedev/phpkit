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
