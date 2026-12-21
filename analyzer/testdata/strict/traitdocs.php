<?php

declare(strict_types=1);

namespace TraitDocs;

interface Message
{
    /** @return static */
    public function with(): Message;

    /** @return list<string> */
    public function names(): array;

    /** @param list<int> $sizes */
    public function take(array $sizes): void;

    /** @return resource|null */
    public function detach();
}

trait Messaging
{
    /** @return static */
    public function with(): Message
    {
        return $this;
    }

    public function names(): array
    {
        return ['a'];
    }

    public function take(array $sizes): void
    {
    }

    public function detach()
    {
        return null;
    }
}

final class Request implements Message
{
    use Messaging;
}

final class Unrelated
{
    use Messaging;
}

class Base
{
    use Messaging;
}

final class Late extends Base implements Message
{
}

/** @return list<string> */
function inherited(Request $request): array
{
    return $request->names();
}

/** @return list<string> */
function declaredOnParent(Late $late): array
{
    return $late->names();
}
