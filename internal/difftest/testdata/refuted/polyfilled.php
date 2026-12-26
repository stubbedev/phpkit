<?php

use Symfony\Component\Clock\DatePoint;

return array_all(
    ['add', 'sub', 'modify', 'setTimestamp', 'setDate', 'setISODate', 'setTime', 'setTimezone', 'setMicrosecond'],
    static function (string $method): bool {
        $attributes = (new ReflectionMethod(DatePoint::class, $method))->getAttributes(NoDiscard::class);

        return count($attributes) === 1 && $attributes[0]->newInstance()->message === 'as DatePoint is immutable';
    },
);
