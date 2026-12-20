<?php

namespace Assert;

/**
 * @method LazyAssertion string(string|callable $message = null, string $propertyPath = null)
 * @method LazyAssertion integer(string|callable $message = null, string $propertyPath = null)
 * @method LazyAssertion notNull(string|callable $message = null, string $propertyPath = null)
 * @method LazyAssertion isInstanceOf(string $className, string|callable $message = null, string $propertyPath = null)
 * @method LazyAssertion all()
 * @method LazyAssertion nullOr()
 */
class LazyAssertion
{
    public function that($value, ?string $propertyPath = null, $defaultMessage = null): static {}
    public function tryAll(): static {}
    public function __call($method, $args): static {}
    public function verifyNow(): bool {}
}
