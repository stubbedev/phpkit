<?php

namespace Illuminate\Http\Resources\Json;

class JsonResource
{
    public function __construct(public mixed $resource)
    {
    }

    public static function make(...$parameters): static
    {
        return new static(...$parameters);
    }

    public static function collection($resource): AnonymousResourceCollection
    {
        return new AnonymousResourceCollection($resource);
    }

    public function toArray($request)
    {
        return [];
    }
}
