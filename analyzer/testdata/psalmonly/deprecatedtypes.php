<?php

namespace Psalmonly\Deprecatedtypes;

/** @deprecated */
interface OldInterface
{
}

/** @deprecated */
final class OldClass
{
}

interface Between extends OldInterface
{
}

abstract class Base implements Between
{
}

final class Child extends Base
{
}

final class Typed
{
    public ?OldClass $native = null;

    /** @var list<OldInterface> */
    public array $documented = [];

    /** @deprecated */
    public string $word = 'a';

    /** @param OldInterface $documented */
    public function handed(OldClass $native, $documented): OldClass
    {
        return $native;
    }

    public function read(self $other): string
    {
        $this->word = 'b';
        if ($other->word !== '') {
            return $this->word . $other->word;
        }

        return 'c';
    }
}
