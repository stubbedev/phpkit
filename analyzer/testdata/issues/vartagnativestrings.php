<?php

namespace VarTagNativeStrings;

final class Handler
{
    public static function handle(): void
    {
    }
}

function strings(): void
{
    /** @var callable-string $function */
    $function = 'strlen';
    /** @var callable-string $method */
    $method = 'VarTagNativeStrings\Handler::handle';
    /** @var callable-string $unknownMethod */
    $unknownMethod = 'Missing\Handler::handle';
    /** @var callable-string $word */
    $word = 'abc';
    /** @var callable-string $empty */
    $empty = '';
    /** @var callable-string $number */
    $number = 1;
    /** @var callable-string|int $either */
    $either = 'abc';
    /** @var decimal-int-string $decimal */
    $decimal = '12';
    /** @var decimal-int-string $negative */
    $negative = '-5';
    /** @var decimal-int-string $padded */
    $padded = '012';
    /** @var decimal-int-string $letters */
    $letters = 'abc';
    /** @var non-decimal-int-string $nonDecimal */
    $nonDecimal = '12';
    /** @var non-decimal-int-string $nonDecimalPadded */
    $nonDecimalPadded = '012';
    /** @var non-decimal-int-string $nonDecimalWord */
    $nonDecimalWord = 'abc';
    echo $function, $method, $unknownMethod, $word, $empty, $number, $either, $decimal, $negative, $padded, $letters, $nonDecimal, $nonDecimalPadded, $nonDecimalWord;
}
