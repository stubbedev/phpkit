<?php

namespace Assert;

/**
 * @method AssertionChain string(string|callable $message = null, string $propertyPath = null)
 * @method AssertionChain integer(string|callable $message = null, string $propertyPath = null)
 * @method AssertionChain notNull(string|callable $message = null, string $propertyPath = null)
 * @method AssertionChain notEmpty(string|callable $message = null, string $propertyPath = null)
 * @method AssertionChain isInstanceOf(string $className, string|callable $message = null, string $propertyPath = null)
 * @method AssertionChain notIsInstanceOf(string $className, string|callable $message = null, string $propertyPath = null)
 */
class AssertionChain
{
    public function __construct($value, $defaultMessage = null, ?string $defaultPropertyPath = null) {}
    public function __call($methodCall, $args): AssertionChain {}
    public function all(): AssertionChain {}
    public function nullOr(): AssertionChain {}
}
