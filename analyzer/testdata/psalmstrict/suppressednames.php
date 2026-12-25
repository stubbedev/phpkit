<?php

namespace SuppressedNames;

/** @psalm-suppress MixedArrayAccess, MixedAssignment */
function unknown(mixed $m): mixed
{
    [$a] = $m;
    ['b' => $b] = $m;
    [[$c]] = $m;
    return [$a, $b, $c];
}

/** @psalm-suppress MixedArrayAccess */
function known(int $i): mixed
{
    [$a] = $i;
    return $a;
}

/** @psalm-suppress PossiblyNullArrayAccess */
function nullable(?array $a, int $i): mixed
{
    [$b] = $a;
    [$c] = $i;
    return [$b, $c];
}

/** @psalm-suppress PossiblyNullArgument */
function arguments(?string $s, int $i): int
{
    return strlen($s) + strlen($i);
}

/** @psalm-suppress MixedArgument */
function mixedArguments(mixed $m, int $i): int
{
    return strlen($m) + strlen($i);
}

/** @psalm-suppress PossiblyNullOperand */
function operands(?int $n, string $s): int
{
    return ($n + 1) * ($s * 1);
}

/** @psalm-suppress MixedReturnStatement */
function returned(mixed $m, ?int $n): int
{
    if ($n === 1) {
        return $m;
    }
    return $n;
}

/** @psalm-suppress NullableReturnStatement */
function returnedNull(mixed $m, ?int $n): int
{
    if ($n === 1) {
        return $m;
    }
    return $n;
}

/** @psalm-suppress MixedFunctionCall, PossiblyNullIterator, PossiblyFalseIterator */
function called(mixed $m, ?\Closure $c, ?array $a, array|false $f, array|int $i): void
{
    $m();
    $c();
    foreach ([...array_keys($a ?? [])] as $k) {
        echo $k;
    }
    foreach ($a as $k => $_) {
        echo $k;
    }
    foreach ($f as $k => $_) {
        echo $k;
    }
    foreach ($i as $k => $_) {
        echo $k;
    }
}

/** @psalm-suppress ArgumentTypeCoercion */
function widerArguments(string $s, int $i, mixed $m): void
{
    echo (new \ReflectionClass($s))->getName();
    echo strlen($i);
    echo strlen($m);
}

/** @psalm-suppress PossiblyInvalidArgument */
function possibleArguments(string|\stdClass $s, \stdClass $o, ?string $n): void
{
    echo strlen($s);
    echo strlen($o);
    echo strlen($n);
}

/** @psalm-suppress InvalidArgument */
function invalidArguments(\stdClass $o, ?string $n, mixed $m, string $s): void
{
    echo strlen($o);
    echo strlen($n);
    echo strlen($m);
    echo (new \ReflectionClass($s))->getName();
}

/** @psalm-suppress PossiblyNullArgument */
function nullBesideInvalid(string|\stdClass|null $s): void
{
    echo strlen($s);
}

/** @psalm-suppress InvalidReturnType */
function declaredReturn(\stdClass $o): int
{
    return $o;
}

/**
 * @return non-empty-string
 * @psalm-suppress LessSpecificReturnStatement, MoreSpecificReturnType
 */
function widerReturn(string $s, bool $b, \stdClass $o): string
{
    if ($b) {
        return $s;
    }
    return $o;
}

final class Suppressed
{
    /** @var non-empty-string */
    public string $text = 'x';

    /** @psalm-suppress PropertyTypeCoercion */
    public function writes(string $s, \stdClass $o): void
    {
        $this->text = $s;
        $this->text = $o;
    }
}
