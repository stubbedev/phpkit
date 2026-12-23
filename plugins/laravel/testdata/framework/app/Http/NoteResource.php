<?php

namespace App\Http;

use App\Models\Note;

/** @mixin Note */
class NoteResource
{
    public function __construct(private Note $note)
    {
    }

    public function __get(string $name): mixed
    {
        return $this->note->$name;
    }

    public function read(): void
    {
        $type1 = $this->at;
        $type2 = $this->id;
        $type3 = $this->owner;
    }
}

/** @mixin Note */
class NoteJson extends \Illuminate\Http\Resources\Json\JsonResource
{
    public function toArray(\Illuminate\Http\Request $request): array
    {
        $type4 = $this->at;
        $type5 = $this->owner;

        return [];
    }
}
