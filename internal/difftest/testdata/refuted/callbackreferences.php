<?php

declare(strict_types=1);

error_clear_last();

final class ReferencedCallbacks
{
    public static function tapped(mixed $value, callable $callback): mixed
    {
        $callback($value);

        return $value;
    }
}

$prefixed = ReferencedCallbacks::tapped(['driver' => 'local'], static function (&$parent): void {
    $parent['prefix'] = 'scoped';
});
$replaced = ReferencedCallbacks::tapped(new DateTimeImmutable('2020-01-01'), static function (&$date): void {
    $date = $date->modify('+1 day');
});

return $prefixed === ['driver' => 'local', 'prefix' => 'scoped']
    && $replaced->format('Y-m-d') === '2020-01-02'
    && error_get_last() === null;
