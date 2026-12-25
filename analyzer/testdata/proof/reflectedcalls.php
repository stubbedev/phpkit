<?php
namespace ReflectedCalls;
/** @return array<\ReflectionAttribute<object>> */
function attributes(string $name): array { return (new \ReflectionClass(\ArrayObject::class))->getAttributes($name, \ReflectionAttribute::IS_INSTANCEOF); }
/** @return array<\ReflectionAttribute<object>> */
function known(): array { return (new \ReflectionClass(\ArrayObject::class))->getAttributes(\Stringable::class, \ReflectionAttribute::IS_INSTANCEOF); }
function invoked(\ReflectionMethod $method, object $on): mixed { return $method->invoke($on, 1); }
function named(\ReflectionFunction $function): mixed { return $function->invokeArgs(['a' => 1]); }
