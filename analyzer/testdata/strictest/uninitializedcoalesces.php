<?php
namespace Strictest\Uninitializedcoalesces;
abstract class Scalar {
    public string $name;
    public ?string $description;
    public ?string $given = null;
    /** @param array{name?: string, description?: string} $config */
    public function __construct(array $config) {
        $this->name = $config['name'] ?? $this->name ?? 'x';
        $this->description = $config['description'] ?? $this->description ?? null;
        $this->given = $this->given ?? null;
    }
    public function later(): ?string { return $this->description ?? null; }
}
