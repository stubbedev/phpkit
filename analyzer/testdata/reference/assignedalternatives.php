<?php

namespace AssignedAlternatives;

use function PHPStan\dumpType;

final class C
{
    public ?C $held = null;

    public function make(): ?C
    {
        return $this->held;
    }

    public function replaced(C|string $x, C|string $y, mixed $m): void
    {
        if (!$x instanceof C || $x = $this->make()) {
            dumpType($x);
        } else {
            dumpType($x);
        }
        dumpType($x);
        if (!($y instanceof C && !$y = $this->make())) {
            dumpType($y);
        }
        if (!$m instanceof C || $m = $this->make()) {
            return;
        }
        dumpType($m);
    }

    public function chained(C|string $s, C|string $t, C|string $u, bool $a): void
    {
        if ($a || !$s instanceof C || $s = $this->make()) {
            dumpType($s);
        }
        if (!$t instanceof C || ($t = $this->make()) || $a) {
            dumpType($t);
        }
        if (!$u instanceof C || ($a && $u = $this->make())) {
            dumpType($u);
        } else {
            dumpType($u);
        }
    }

    public function ternary(C|string $x, C|string $y): void
    {
        $kept = (!$x instanceof C || $x = $this->make()) ? [$x] : [$x, $x];
        dumpType($kept);
        while (!$y instanceof C || $y = $this->make()) {
            dumpType($y);
        }
        dumpType($y);
    }
}
