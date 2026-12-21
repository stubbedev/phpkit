<?php

namespace ArithmeticErrors;

/**
 * @param numeric-string $numeric
 * @param 5|'x' $mostly
 * @param int|string $either
 */
function operands(string $text, ?string $nullable, object $object, string $numeric, int|string $mostly, int|string $either): void
{
    $errors = [$text - 1, 1 + $text, $text * 2, $text / 2, $text % 2, $text << 2, -$text, +$text, $nullable + 1, $object + 1, 'x' + 1];
    $numbers = [$text ** 2, $numeric - 1, $mostly + 1, $either + 1, -$numeric];
}
