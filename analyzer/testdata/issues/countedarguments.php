<?php

namespace CountedArguments;

class Document
{
    public function __construct()
    {
        $given = func_get_args();
        echo count($given);
    }
}

class Card extends Document
{
}

class Own extends Document
{
    public function __construct()
    {
        parent::__construct('own', 1);
    }
}

class Numbered
{
    public function __construct(int $first)
    {
        echo $first + func_num_args();
    }
}

function made(): void
{
    new Document('a');
    new Card(['a'], true);
    new Numbered(1, 2);
    new class ('a') extends Document {
    };
    new Own();
}

function wrong(): void
{
    new Own('a');
    new Numbered();
    new Numbered('a', 2);
}
