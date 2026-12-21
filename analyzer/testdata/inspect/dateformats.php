<?php

namespace Inspect\DateFormats;

class Point extends \DateTimeImmutable
{
    public function later(\DateInterval $interval): void
    {
        $added = parent::add($interval);
        $modified = parent::modify('+1 day');
        $moved = $this->setTime(1, 2);
    }
}

function formats(\DateTimeInterface $at, string $any, bool $flag): void
{
    $seconds = $at->format('U.u');
    $micro = $at->format('u');
    $wholeMicro = date('u');
    $weekday = $at->format('N');
    $month = date('m');
    $half = date('A');
    $either = date($flag ? 'Y' : 'D');
    $dashed = date('Y-m-d');
    $twoDots = date('d.m.Y');
    $literal = date('-');
    $unknown = $at->format($any);
}
