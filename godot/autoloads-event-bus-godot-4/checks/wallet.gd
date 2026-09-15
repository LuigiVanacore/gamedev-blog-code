class_name Wallet
## No autoload and no instance: static members are enough here.

static var coins := 0


static func change_for(price: int, paid: int) -> int:
	return paid - price
