<?php

namespace Heirs;

interface Named
{
}

class Root implements Named
{
}

class Middle extends Root
{
}

final class Leaf extends middle
{
}

if (PHP_VERSION_ID > 1) {
    class Twice extends Middle
    {
    }
} else {
    class Twice extends Root
    {
    }
}

class Circle extends Round
{
}

class Round extends Circle
{
}
