<?php

namespace CatchStates;

class Missing extends \RuntimeException
{
}

class Refused extends \LogicException
{
}

interface Finder
{
    /** @throws Missing */
    public function find(string $name): string;
}

final class OwnProperty extends \ReflectionProperty
{
}

function reflected(\ReflectionParameter $p, Finder $f): bool
{
    try {
        if (($t = $p->getType()) instanceof \ReflectionNamedType && !$t->isBuiltin()) {
            $f->find('a');
        }
    } catch (Missing $e) {
        return $p->getType()->allowsNull();
    }

    return true;
}

function warned(\ReflectionParameter $p, Finder $f): bool
{
    try {
        if (($t = $p->getType()) instanceof \ReflectionNamedType && !$t->isBuiltin()) {
            $f->find('a');
        }
    } catch (\Exception $e) {
        return $p->getType()->allowsNull();
    }

    return true;
}

function overridden(\ReflectionProperty $p, Finder $f): bool
{
    try {
        if (($t = $p->getType()) instanceof \ReflectionNamedType) {
            $f->find('a');
        }
    } catch (Missing $e) {
        return $p->getType()->allowsNull();
    }

    return true;
}

function thrown(Finder $f, bool $refuse): string
{
    $found = null;
    try {
        if ($refuse) {
            throw new Refused('no');
        }
        $found = 'a';
        $f->find($found);
    } catch (Refused $e) {
        return strtolower($found);
    } catch (Missing $e) {
        return strtolower($found);
    }

    return $found;
}

function caughtBefore(Finder $f, bool $refuse): string
{
    $found = null;
    try {
        if ($refuse) {
            throw new Refused('no');
        }
        $found = 'a';
        $f->find($found);
    } catch (\LogicException $e) {
        return '';
    } catch (\Exception $e) {
        return strtolower($found);
    }

    return $found;
}

function unknown(Finder $f, callable $any): string
{
    $found = null;
    try {
        $any();
        $found = 'a';
        $f->find($found);
    } catch (Missing $e) {
        return strtolower($found);
    }

    return $found;
}

function onlyBuiltins(string $text): string
{
    $found = null;
    try {
        $length = strlen($text);
        $found = str_repeat('a', $length);
    } catch (Missing $e) {
        return strtolower($found);
    }

    return $found;
}
