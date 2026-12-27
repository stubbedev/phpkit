<?php

namespace Extended;

class_alias(\ArrayObject::class, 'Extended\Items');

class Property extends \ReflectionProperty
{
}

class Listed extends Items
{
}

class Size implements \Countable
{
}
