<?php

namespace GlobalWildcards;

const LEVEL_LOW = 1;
const LEVEL_HIGH = 'high';

function takesInt(int $i): void {}
function takesString(string $s): void {}

interface Subscriber
{
    /** @return list<\E_USER_*> */
    public function levels(): array;

    /** @return list<LEVEL_*> */
    public function own(): array;

    /** @return list<E_USER_*> */
    public function fallback(): array;

    /** @return list<\NO_SUCH_PREFIX_*> */
    public function unmatched(): array;

    /** @return list<Undefined> */
    public function named(): array;
}

function read(Subscriber $s): void
{
    foreach ($s->levels() as $level) {
        takesInt($level);
        takesString($level);
    }
    foreach ($s->own() as $level) {
        takesInt($level);
    }
    foreach ($s->fallback() as $level) {
        takesInt($level);
    }
    foreach ($s->unmatched() as $level) {
        takesInt($level);
    }
}
