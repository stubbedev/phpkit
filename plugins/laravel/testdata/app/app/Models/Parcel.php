<?php
namespace App\Models;

use Database\Factories\ParcelFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

class Parcel extends Model
{
    /** @use HasFactory<ParcelFactory> */
    use HasFactory;
    use Archives;
}
