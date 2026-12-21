<?php

namespace NarrowedTemplates;

/** @template T of \UnitEnum|string|int */
final class Tokens
{
    /** @param T $token */
    public function name(int|string|\UnitEnum $token): int|string
    {
        if ($token instanceof \UnitEnum) {
            return $token->name;
        }
        return $token;
    }

    /**
     * @param T $token
     * @return T
     */
    public function same(int|string|\UnitEnum $token): int|string|\UnitEnum
    {
        if (is_string($token)) {
            return $token;
        }
        return $token;
    }

    /** @param T $token */
    public function wrong(int|string|\UnitEnum $token): string
    {
        if ($token instanceof \UnitEnum) {
            return '';
        }
        return $token;
    }
}
