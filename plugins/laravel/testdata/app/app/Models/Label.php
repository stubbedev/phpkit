<?php
namespace App\Models;

use App\Collections\TagCollection;
use Illuminate\Database\Eloquent\HasCollection;
use Illuminate\Database\Eloquent\Model;

class Label extends Model
{
    /** @use HasCollection<TagCollection> */
    use HasCollection;
}
