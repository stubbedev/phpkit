<?php

use Symfony\Component\Console\Color;
use Symfony\Component\Console\Exception\InvalidArgumentException;

final class NamedOption
{
    public function __toString(): string
    {
        return 'bold';
    }
}

$kept = [];
foreach (['bold', 'underscore', 'blink', 'reverse', 'conceal', 'other', '', 0, 1, -1, 2.0, true, false, [], ['bold'], new NamedOption(), new \stdClass()] as $option) {
    try {
        $color = new Color('', '', [$option]);
        array_push($kept, ...array_keys((new \ReflectionProperty(Color::class, 'options'))->getValue($color)));
    } catch (InvalidArgumentException|\TypeError) {
    }
}

return $kept === ['bold', 'underscore', 'blink', 'reverse', 'conceal'];
