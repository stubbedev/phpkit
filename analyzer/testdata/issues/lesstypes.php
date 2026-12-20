<?php

namespace App\LessTypes;

/**
 * @template TKey
 * @template TValue
 * @template TExtra = mixed
 */
class Pairs
{
}

/**
 * @extends Pairs<int>
 */
final class Short extends Pairs
{
}

/**
 * @extends Pairs<int, string>
 */
final class Enough extends Pairs
{
}
