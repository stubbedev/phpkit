<?php

namespace Features\DeprecatedTraits;

#[\Deprecated]
class OldClass
{
}

#[\Deprecated]
trait OldTrait
{
}

#[\Deprecated]
interface OldInterface
{
}

#[\Deprecated]
const OLD = 1;

class UsesOld
{
    use OldTrait;
}

echo OLD;
