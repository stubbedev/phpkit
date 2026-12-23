<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Casts\AsEnumCollection;
use Illuminate\Database\Eloquent\Casts\Attribute;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Note extends Model
{
    use HasFactory;

    protected $casts = ['at' => 'datetime'];

    protected function casts(): array
    {
        return ['pinned' => 'boolean', 'owners' => AsEnumCollection::of(Tone::class)];
    }

    public function owner(): BelongsTo
    {
        return $this->belongsTo(Owner::class);
    }

    public function tags()
    {
        return $this->hasMany(Owner::class);
    }

    public function firstTag()
    {
        return $this->hasOne(Owner::class)->latest();
    }

    protected function nick(): Attribute
    {
        return Attribute::make(get: fn (): string => 'a');
    }

    protected function short(): Attribute
    {
        return new Attribute(get: function (mixed $value): ?int {
            return null;
        });
    }

    protected function untyped(): Attribute
    {
        return Attribute::get(fn () => 'a');
    }

    protected function written(): Attribute
    {
        return Attribute::set(fn (string $value): string => $value);
    }

    protected static function booted(): void
    {
        static::saved(function ($note) {
            $type1 = $note;
        });
        static::creating(fn ($note) => $seen = $note);
        self::registerModelEvent('custom', function ($note) {
            $type2 = $note;
        });
    }
}
