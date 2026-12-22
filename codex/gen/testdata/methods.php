<?php

interface Traversable {}

interface IteratorAggregate extends Traversable
{
    public function getIterator();
}

class Failure extends Exception {}

class Exception {}

class Kept
{
    public function existing() {}
}

class Nodes extends Kept implements Traversable {}

class Breaks implements Traversable {}

class PDOStatement implements Traversable {}
