<?php

namespace Assert;

abstract class Assert
{
    public static function that($value, $defaultMessage = null, ?string $defaultPropertyPath = null): AssertionChain {}
    public static function thatAll($values, $defaultMessage = null, ?string $defaultPropertyPath = null): AssertionChain {}
    public static function thatNullOr($value, $defaultMessage = null, ?string $defaultPropertyPath = null): AssertionChain {}
    public static function thatAllNullOr($values, $defaultMessage = null, ?string $defaultPropertyPath = null): AssertionChain {}
    public static function lazy(): LazyAssertion {}
}
