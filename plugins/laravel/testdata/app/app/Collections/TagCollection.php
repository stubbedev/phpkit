<?php
namespace App\Collections;

use App\Models\Tag;
use Illuminate\Database\Eloquent\Collection;

/** @extends Collection<int, Tag> */
class TagCollection extends Collection
{
    public function names(): array
    {
        return [];
    }
}
