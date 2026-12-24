<?php

class TimedValue
{
    protected const TYPE = 1;

    public static function generate(): string
    {
        return createdFrom(static::TYPE);
    }
}

function createdFrom(int $type): string
{
    return (string) $type;
}
