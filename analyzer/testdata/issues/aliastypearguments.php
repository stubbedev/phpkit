<?php

namespace App\AliasTypeArguments;

class Plain
{
}

class Animal
{
}

/** @template T */
class Box
{
}

/** @template T of Animal */
class Cage
{
}

/**
 * @template T
 * @template U = int
 */
class Pair
{
}

/**
 * @phpstan-type Excess Box<int, string>
 * @phpstan-type Nested array{box: list<Plain<int>>}
 * @phpstan-type Unbound Cage<int>
 * @phpstan-type Through list<Excess>
 * @phpstan-type Fine Box<Cage<Animal>>
 * @phpstan-type Defaulted Pair<int>
 */
class Holder
{
}

/**
 * @phpstan-import-type Excess from Holder
 * @phpstan-type Again Excess|null
 */
interface Importer
{
}

/** @phpstan-type Unused Box<int, string> */
trait Orphan
{
}

/** @phpstan-type Used Box<int, string> */
trait Shared
{
}

final class User
{
    use Shared;
}
