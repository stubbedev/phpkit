<?php

declare(strict_types=1);

$print = static fn (Stringable|string|int|float|bool $choice): string => sprintf('[%s] %s', 'key', $choice);
$stringable = new class {
    public function __toString(): string
    {
        return 'choice';
    }
};

return $print(true) === '[key] 1'
    && $print(false) === '[key] '
    && $print(1) === '[key] 1'
    && $print(1.5) === '[key] 1.5'
    && $print('choice') === '[key] choice'
    && $print($stringable) === '[key] choice';
