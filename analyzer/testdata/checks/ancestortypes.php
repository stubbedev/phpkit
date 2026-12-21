<?php

namespace Checks\AncestorTypes;

class Plain
{
}

/** @implements \IteratorAggregate<int, string> */
class Lines implements \IteratorAggregate
{
    public function getIterator(): \Iterator
    {
        return new \ArrayIterator(['a']);
    }
}

/** @extends \Traversable<int, string> */
interface Texts extends \Traversable
{
}

/** @extends Lines<string> */
class ValueOnly extends Lines
{
}

/** @extends Lines<int, string> */
class KeyAndValue extends Lines
{
}

/** @extends Texts<string> */
interface MoreTexts extends Texts
{
}

/** @extends Lines<int, string> */
class Unrelated extends Plain
{
}

/** @extends \RecursiveDirectoryIterator<string, \SplFileInfo> */
class Directory extends \RecursiveDirectoryIterator
{
}

/** @extends \ArrayObject<string> */
class HalfGeneric extends \ArrayObject
{
}

/** @extends \ArrayObject<int, string> */
class Generic extends \ArrayObject
{
}

/** @extends \SplStack<int> */
class Stack extends \SplStack
{
}

/** @implements \ArrayAccess<int> */
abstract class Access implements \ArrayAccess
{
}
