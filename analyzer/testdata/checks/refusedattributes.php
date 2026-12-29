<?php

namespace Checks\RefusedAttributes;

#[\Attribute(\Attribute::TARGET_CLASS)]
final class OnClasses
{
}

function evaluated(): void
{
    eval('return $a[];');
    eval('function a(array $a): mixed { return $a[]; }');
    eval('function &b(array &$a) { return $a[]; }');
    eval('function &c(array &$a): Generator { yield $a[]; }');
    eval('$f = fn($a) => $a[];');
    eval('$f = fn&($a) => $a[];');
    eval('#[Attribute] function d() {}');
    eval('#[Override] function e() {}');
    eval('#[\Override] function f() {}');
    eval('$f = #[Override] function () {};');
    eval('#[Attribute] #[Attribute] class A {}');
    eval('namespace N; #[Attribute] function g() {}');
    eval('#[DelayedTargetValidation] #[Override] function h() {}');
    eval('#[\Checks\RefusedAttributes\OnClasses] function i() {}');
    eval('#[Attribute] abstract class B {}');
    eval('#[SensitiveParameter] class C {}');
    eval('function j(): void { yield 1; }');
    eval('function k(): int { yield 1; }');
    eval('function l(): IteratorAggregate { yield 1; }');
    eval('function m(): ?Generator { yield 1; }');
    eval('function n(): object { yield 1; }');
    eval('function o(): iterable { yield 1; }');
    eval('$f = fn(): int => yield 1;');
    eval('function p() { yield 1; }');
}
