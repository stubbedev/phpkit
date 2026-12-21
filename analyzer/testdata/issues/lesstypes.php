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

/**
 * @template TKey
 * @template TValue
 */
class Couple
{
}

/**
 * @extends Couple<int>
 */
final class Single extends Couple
{
}

/**
 * @template TFirst
 * @template TSecond
 * @template TThird
 * @template TFourth = mixed
 */
class Four
{
}

/**
 * @extends Four<int>
 */
final class OneOfFour extends Four
{
}

/**
 * @extends Four<int, string>
 */
final class TwoOfFour extends Four
{
}
