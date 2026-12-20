<?php

namespace App\ParamTags;

/**
 * @param int<0, 4> $bytes
 * @param string $ip
 */
function anonymize(string $ip): string
{
    return $ip;
}

trait Formats
{
    /**
     * @param string $format
     * @param mixed ...$values
     */
    public function format(string $format, mixed ...$values): string
    {
        return sprintf($format, ...$values);
    }

    /** @param int $width */
    abstract public function pad(string $text): string;
}
