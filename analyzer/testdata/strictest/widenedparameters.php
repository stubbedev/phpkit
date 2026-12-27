<?php

namespace Strictest\WidenedParameters;

interface Stamped
{
    public function setTimestamp(float|int|string $timestamp): static;
}

class Moment extends \DateTime implements Stamped
{
    public function setTimestamp(float|int|string $timestamp): static
    {
        return parent::setTimestamp((int) $timestamp);
    }
}

class Counted
{
    /** @param positive-int $count */
    public function count(int $count): void
    {
        echo $count;
    }
}

interface Texts
{
    public function count(int|string $count): void;
}

class Widened extends Counted implements Texts
{
    public function count(int|string $count): void
    {
        echo $count;
    }
}

class Untyped extends Widened
{
    public function count($count): void
    {
        echo $count;
    }
}
