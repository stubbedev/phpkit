<?php

declare(strict_types=1);

namespace IntervalFormatArguments;

/**
 * @param array{\DateInterval, string} $both
 */
function formats(\DateInterval $interval, array $both): string
{
    return date_interval_format(...$both)
        . date_interval_format(format: '%a', object: $interval)
        . date_interval_format($interval, '%a');
}

function missing(\DateInterval $interval): void
{
    echo date_interval_format();
    echo date_interval_format($interval);
    echo date_interval_format(format: '%a');
}
