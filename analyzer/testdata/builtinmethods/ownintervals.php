<?php

namespace App\OwnIntervals;

use DateInterval;

class Interval extends DateInterval
{
    public static function parsed(string $text): static
    {
        return parent::createFromDateString($text);
    }

    public static function unparsed(string $text): DateInterval
    {
        return parent::createFromDateString($text);
    }
}
