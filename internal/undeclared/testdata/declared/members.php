<?php

declare(strict_types=1);

namespace Declared\Members;

enum Suit: string
{
    case Hearts = 'h';
    case Spades = 's';

    public static function best(): self
    {
        return self::Spades;
    }
}

final class Card
{
    /** @param positive-int $rank */
    public function __construct(
        private readonly Suit $suit,
        readonly int $rank,
        public private(set) ?string $note = null,
    ) {
    }

    public function suit(): Suit
    {
        return $this->suit;
    }

    public function noted(string $note): static
    {
        $card = clone $this;
        $card->note = $note;

        return $card;
    }
}

final readonly class Point
{
    public function __construct(private float $x, private float $y)
    {
    }

    public static function origin(): self
    {
        return new self(0, 0);
    }

    public function length(): float
    {
        return sqrt($this->x ** 2 + $this->y ** 2);
    }
}

class Deck
{
    private const int LIMIT = 52;

    private static ?Deck $last = null;

    /** @var list<Card> */
    private array $cards = [];

    /** @var array<string, int> */
    private array $counts = [];

    private ?Card $top = null;

    private string|int|null $label = null;

    private bool $shuffled = false;

    private float $weight = 0;

    public string $title = 'deck' {
        set(string $value) => trim($value);
    }

    public static function last(): ?Deck
    {
        return self::$last;
    }

    public function isLast(): bool
    {
        return $this === self::$last;
    }

    public function add(Card $card): void
    {
        if (count($this->cards) >= self::LIMIT) {
            return;
        }
        self::$last = $this;
        $this->cards[] = $card;
        $this->top = $card;
        $this->count($card->suit()->value, 1);
        $this->weigh(2);
    }

    public function rename(bool $numbered): void
    {
        $this->label = $numbered ? 7 : 'seven';
    }

    public function forget(): void
    {
        $this->top = null;
        $this->label = null;
    }

    public function shuffle(): static
    {
        if (!$this->shuffled) {
            shuffle($this->cards);
            $this->shuffled = true;
        }

        return $this;
    }

    public function label(): string
    {
        if (is_int($this->label)) {
            return $this->ordinal($this->label, null);
        }

        return $this->label ?? $this->ordinal(1, 'st');
    }

    public function top(): ?Card
    {
        return $this->top;
    }

    /** @return array<string, int> */
    public function counts(): array
    {
        return $this->counts;
    }

    public function weight(): float
    {
        return $this->weight;
    }

    private function count(string $suit, int $by): void
    {
        $this->counts[$suit] = ($this->counts[$suit] ?? 0) + $by;
    }

    private function weigh(float $more): void
    {
        $this->weight += $more;
    }

    private function ordinal(int $number, ?string $suffix): string
    {
        return $number . ($suffix ?? 'th');
    }
}

function played(): void
{
    $deck = new Deck();
    $card = new Card(Suit::best(), 3);
    $deck->add($card->noted('first'));
    $deck->rename(true);
    echo $deck->label(), $deck->shuffle()->weight(), $deck->top()?->rank, $deck->title;
    foreach ($deck->counts() as $suit => $count) {
        echo $suit, $count;
    }
    $length = Point::origin()->length();
    var_dump($length, Deck::last(), $deck->isLast());
}
