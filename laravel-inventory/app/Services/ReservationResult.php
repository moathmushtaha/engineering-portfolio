<?php
declare(strict_types=1);
namespace App\Services;

final readonly class ReservationResult
{
    public function __construct(public string $requestId,public string $sku,public int $quantity,public bool $created) {}
    public function toArray(): array
    {
        return ['requestId'=>$this->requestId,'sku'=>$this->sku,'quantity'=>$this->quantity];
    }
}
