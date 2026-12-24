<?php

namespace ExcludedClassNames;

abstract class Atom {}
class TString extends Atom {}
class TLiteral extends TString {}
class TNonEmptyLiteral extends TLiteral {}
final class TFloat extends Atom {}

function f(Atom $c): bool
{
    if ($c instanceof TLiteral) {
        return false;
    }
    if ($c::class === TFloat::class) {
        return true;
    }
    if ($c::class === TString::class || $c::class === TNonEmptyLiteral::class) {
        return true;
    }
    return false;
}

function g(Atom $c): bool
{
    if ($c instanceof TLiteral) {
        return false;
    }
    return $c::class === TNonEmptyLiteral::class;
}

function h(Atom $c): bool
{
    if ($c instanceof TLiteral) {
        return false;
    }
    return get_class($c) === TNonEmptyLiteral::class;
}
