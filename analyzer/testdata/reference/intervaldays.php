<?php

namespace IntervalDays;

use function PHPStan\dumpType;

function between(\DateTimeImmutable $a, \DateTime $b, \DateTimeInterface $c): void
{
    dumpType($a->diff($b)->format('%a'));
    dumpType($c->diff($b)->format('%a'));
    dumpType(date_diff($a, $b)->format('%a'));
    dumpType(date_interval_format($a->diff($b), '%a'));
    dumpType((clone $a->diff($b))->format('%a'));
    dumpType($a->diff($b)->format('%R%a'));
    dumpType($a->diff($b)->format('%r%a'));
    dumpType($a->diff($b)->format('%y.%a'));
    $interval = $a->diff($b);
    dumpType($interval->format('%a'));
    if ($interval->format('%a') > 5) {
        echo 1;
    }
}

function perhaps(\DateInterval $interval, \DateTimeImmutable $a, \DateTimeImmutable $b, bool $which): void
{
    dumpType($interval->format('%a'));
    dumpType(date_interval_format($interval, '%a'));
    dumpType((new \DateInterval('P1D'))->format('%a'));
    dumpType(($which ? $interval : $a->diff($b))->format('%a'));
}
