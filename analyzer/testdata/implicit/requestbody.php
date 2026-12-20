<?php

namespace App\Implicit;

final class Request
{
    /**
     * @param array<array-key, mixed> $post
     * @param array<array-key, mixed> $files
     */
    public static function create(array $post, array $files): self
    {
        return new self();
    }

    public static function fromBody(): self
    {
        [$post, $files] = request_parse_body();

        return self::create($post, $files);
    }
}
