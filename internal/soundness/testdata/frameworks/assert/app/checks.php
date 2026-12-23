<?php

namespace App;

use Webmozart\Assert\Assert;

function checksString(mixed $value): void
{
    Assert::string($value);
    $checked = $value;
}

function checksStringNotEmpty(mixed $value): void
{
    Assert::stringNotEmpty($value);
    $checked = $value;
}

function checksInteger(mixed $value): void
{
    Assert::integer($value);
    $checked = $value;
}

function checksIntegerish(mixed $value): void
{
    Assert::integerish($value);
    $checked = $value;
}

function checksPositiveInteger(mixed $value): void
{
    Assert::positiveInteger($value);
    $checked = $value;
}

function checksNatural(mixed $value): void
{
    Assert::natural($value);
    $checked = $value;
}

function checksNotNegativeInteger(mixed $value): void
{
    Assert::notNegativeInteger($value);
    $checked = $value;
}

function checksFloat(mixed $value): void
{
    Assert::float($value);
    $checked = $value;
}

function checksNumeric(mixed $value): void
{
    Assert::numeric($value);
    $checked = $value;
}

function checksBoolean(mixed $value): void
{
    Assert::boolean($value);
    $checked = $value;
}

function checksScalar(mixed $value): void
{
    Assert::scalar($value);
    $checked = $value;
}

function checksObject(mixed $value): void
{
    Assert::object($value);
    $checked = $value;
}

function checksResource(mixed $value): void
{
    Assert::resource($value);
    $checked = $value;
}

function checksIsCallable(mixed $value): void
{
    Assert::isCallable($value);
    $checked = $value;
}

function checksIsArray(mixed $value): void
{
    Assert::isArray($value);
    $checked = $value;
}

function checksIsArrayAccessible(mixed $value): void
{
    Assert::isArrayAccessible($value);
    $checked = $value;
}

function checksIsCountable(mixed $value): void
{
    Assert::isCountable($value);
    $checked = $value;
}

function checksIsIterable(mixed $value): void
{
    Assert::isIterable($value);
    $checked = $value;
}

function checksIsEmpty(mixed $value): void
{
    Assert::isEmpty($value);
    $checked = $value;
}

function checksNotEmpty(mixed $value): void
{
    Assert::notEmpty($value);
    $checked = $value;
}

function checksNull(mixed $value): void
{
    Assert::null($value);
    $checked = $value;
}

function checksNotNull(mixed $value): void
{
    Assert::notNull($value);
    $checked = $value;
}

function checksTrue(mixed $value): void
{
    Assert::true($value);
    $checked = $value;
}

function checksFalse(mixed $value): void
{
    Assert::false($value);
    $checked = $value;
}

function checksNotFalse(mixed $value): void
{
    Assert::notFalse($value);
    $checked = $value;
}

function checksIsList(mixed $value): void
{
    Assert::isList($value);
    $checked = $value;
}

function checksIsNonEmptyList(mixed $value): void
{
    Assert::isNonEmptyList($value);
    $checked = $value;
}

function checksIsMap(mixed $value): void
{
    Assert::isMap($value);
    $checked = $value;
}

/** @param array<string, int> $value */
function checksIsNonEmptyMap(array $value): void
{
    Assert::isNonEmptyMap($value);
    $checked = $value;
}

function checksClassExists(mixed $value): void
{
    Assert::classExists($value);
    $checked = $value;
}

function checksInterfaceExists(mixed $value): void
{
    Assert::interfaceExists($value);
    $checked = $value;
}

function checksNullOrString(mixed $value): void
{
    Assert::nullOrString($value);
    $checked = $value;
}

function checksNullOrInteger(mixed $value): void
{
    Assert::nullOrInteger($value);
    $checked = $value;
}

function checksAllString(mixed $value): void
{
    Assert::allString($value);
    $checked = $value;
}

function checksAllInteger(mixed $value): void
{
    Assert::allInteger($value);
    $checked = $value;
}

/** @param list<int|null> $value */
function checksAllNotNull(array $value): void
{
    Assert::allNotNull($value);
    $checked = $value;
}

function checksAllNullOrString(mixed $value): void
{
    Assert::allNullOrString($value);
    $checked = $value;
}

function checksLower(mixed $value): void
{
    Assert::lower($value);
    $checked = $value;
}

function checksUpper(mixed $value): void
{
    Assert::upper($value);
    $checked = $value;
}

function checksUuid(mixed $value): void
{
    Assert::uuid($value);
    $checked = $value;
}

function checksAlnum(mixed $value): void
{
    Assert::alnum($value);
    $checked = $value;
}

function checksDigits(mixed $value): void
{
    Assert::digits($value);
    $checked = $value;
}

function checksNegativeInteger(mixed $value): void
{
    Assert::negativeInteger($value);
    $checked = $value;
}

function instances(mixed $value): void
{
    Assert::isInstanceOf($value, \ArrayObject::class);
    $checked = $value;
}

function notInstances(mixed $value): void
{
    Assert::notInstanceOf($value, \ArrayObject::class);
    $checked = $value;
}

function either(mixed $value): void
{
    Assert::isInstanceOfAny($value, [\ArrayObject::class, \Closure::class]);
    $checked = $value;
}

function exact(mixed $value): void
{
    Assert::same($value, 1);
    $checked = $value;
}

function inexact(mixed $value): void
{
    Assert::notSame($value, 5);
    $checked = $value;
}

function among(mixed $value): void
{
    Assert::oneOf($value, [1, 'a', null]);
    $checked = $value;
}

function atLeast(mixed $value): void
{
    Assert::greaterThan($value, 3);
    $checked = $value;
}

function starting(mixed $value): void
{
    Assert::startsWith($value, 'a');
    $checked = $value;
}

function allInstances(mixed $value): void
{
    Assert::allIsInstanceOf($value, \ArrayObject::class);
    $checked = $value;
}

function nullOrInstances(mixed $value): void
{
    Assert::nullOrIsInstanceOf($value, \ArrayObject::class);
    $checked = $value;
}

function subclasses(mixed $value): void
{
    Assert::subclassOf($value, \Exception::class);
    $checked = $value;
}

function implementing(mixed $value): void
{
    Assert::implementsInterface($value, \Countable::class);
    $checked = $value;
}

function keyed(mixed $value): void
{
    Assert::isArray($value);
    Assert::keyExists($value, 'a');
    $checked = $value;
}

function counted(mixed $value): void
{
    Assert::isArray($value);
    Assert::count($value, 2);
    $checked = $value;
}

function methods(object $value): void
{
    Assert::methodExists($value, 'count');
    $checked = $value;
}

function passing(): void
{
    checksResource(fopen('php://memory', 'r'));
    checksClassExists(\ArrayObject::class);
    checksInterfaceExists(\Countable::class);
    checksAllString(['a']);
    checksUpper('ABC');
    checksUuid('123e4567-e89b-42d3-a456-426614174000');
    subclasses(\RuntimeException::class);
}
