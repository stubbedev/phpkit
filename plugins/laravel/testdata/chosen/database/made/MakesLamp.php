<?php

namespace Made;

use App\Models\Lamp;
use Illuminate\Database\Eloquent\Factories\Factory;
use Illuminate\Database\Eloquent\Factories\Attributes\UseModel;

#[UseModel(Lamp::class)]
class MakesLamp extends Factory
{
    public function definition(): array
    {
        return [];
    }
}
