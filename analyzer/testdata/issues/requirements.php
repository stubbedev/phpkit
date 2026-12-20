<?php

namespace App\Requirements;

class Model
{
    public function save(): bool
    {
        return true;
    }
}

interface HasName
{
}

/**
 * @phpstan-require-extends Model
 * @phpstan-require-implements HasName
 */
trait Persists
{
    public function persist(): bool
    {
        return $this->save() && $this->missing();
    }
}

/** @phpstan-require-extends Model */
interface Stored
{
}

class Good extends Model implements HasName, Stored
{
    use Persists;
}

class Bad implements Stored
{
    use Persists;
}

/** @phpstan-sealed Circle|Square */
abstract class Shape
{
}

final class Circle extends Shape
{
}

final class Square extends Shape
{
}

final class Triangle extends Shape
{
}
