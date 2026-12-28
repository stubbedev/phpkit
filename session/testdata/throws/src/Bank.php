<?php

namespace Bank;

class Refused extends \RuntimeException {}

function pays(int $n): int { if ($n < 0) { throw new \InvalidArgumentException('no'); } return $n; }

function catching(int $n): int { try { return pays($n); } catch (\InvalidArgumentException) { return 0; } }

function catchingParent(int $n): int { try { return pays($n); } catch (\LogicException) { return 0; } }

function catchingOther(int $n): int { try { return pays($n); } catch (Refused) { return 0; } }

function catchingBeneath(int $n): int { try { return refuses($n); } catch (Refused) { return 0; } }

function refuses(int $n): int { if ($n > 9) { throw new \RuntimeException('no'); } return pays($n); }

function throughTwo(int $n): int { return refuses($n); }

function runsAnything(callable $f): void { $f(); }

function throughOpen(): void { runsAnything('phpinfo'); }

function guardsOpen(): void { try { runsAnything('phpinfo'); } catch (\Throwable) { } }

function guardsExceptions(): void { try { runsAnything('phpinfo'); } catch (\Exception) { } }

function countsDown(int $n): int { return $n === 0 ? pays($n) : countsDown($n - 1); }

function ping(int $n): int { return pong($n); }

function pong(int $n): int { return $n === 0 ? 0 : ping($n); }

function elsewhere(int $n): int { return \Shared\checks($n); }

function untyped($n): int { return pays($n); }

/** @throws Refused */
function tagged(int $n): int { return pays($n); }

function throughTag(int $n): int { return tagged($n); }

interface Account
{
    public function take(int $n): int;
}

abstract class Kept implements Account
{
    private int $left = 0;

    public function __construct(int $left) { $this->left = pays($left); }

    public function left(): int { return $this->left; }

    public function spend(int $n): void { $this->left = $this->left - pays($n); }

    public function both(int $n): int { return $this->take($n) + self::least(); }

    private static function least(): int { throw new \UnderflowException(); }
}

final class Open extends Kept
{
    public function take(int $n): int { throw new Refused(); }
}

final class Shut extends Kept
{
    /** @throws \DomainException */
    public function take(int $n): int { throw new \DomainException(); }
}

final class Failing
{
    public function __construct() { throw new Refused(); }
}

interface Unmade { public function make(): void; }

function takes(Account $a): int { return $a->take(1); }

function opens(): Open { return new Open(1); }

function fails(): void { try { new Failing(); } catch (\DomainException) { } }

function makes(Unmade $u): void { $u->make(); }

function closes(int $n): int { $f = fn(int $x): int => pays($x); return $f($n); }

function callsNamed(int $n): int { return array_sum(array_map(pays(...), [$n])); }

function finallyPays(int $n): int { try { return $n; } finally { pays($n); } }

function catchesInCatch(int $n): int { try { return refuses($n); } catch (\RuntimeException) { return pays($n); } }

class Shown { public int $width = 1; public int $height = 1; protected int $kept = 0; }

final class Hooked extends Shown { public int $width { get { throw new Refused(); } } }

function readsShown(Shown $s): int { return $s->width; }

function readsPlain(Shown $s): int { return $s->height; }

function writesShown(Shown $s): void { $s->width = 2; }

function readsHooked(Hooked $h): int { return $h->width; }

function readsAny(object $o): mixed { return $o->any; }

function finallyGoesOn(int $n): int { try { $m = $n; } finally { pays($n); } return $m; }
