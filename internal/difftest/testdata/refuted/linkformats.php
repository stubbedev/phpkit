<?php

use Symfony\Component\ErrorHandler\ErrorRenderer\FileLinkFormatter;

$held = new ReflectionProperty(FileLinkFormatter::class, 'fileLinkFormat');
$formats = ['phpstorm', 'myide://%f:%l', 'myide://%f:%l&/a>/b', '', 'unknown', null, ['myide://%f:%l', '/a', '/b']];

return array_filter($formats, static fn (string|array|null $format): bool => !is_array($held->getValue(new FileLinkFormatter($format)))) === []
    && $held->getValue(new FileLinkFormatter('myide://%f:%l')) === ['myide://%f:%l'];
