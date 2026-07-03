package main

import "github.com/Dasongzi1366/AutoGo/images"

const kingdomHomeColors = "1522,62,416383-101010,1292,828,ffc34a-101010,66,570,df994c-101010,105,790,9f0821-101010"

func isKingdomHome() bool {
	return images.DetectsMultiColors(kingdomHomeColors, 0.9, 0)
}

func isKingdomAffairsPage() bool {
	return images.DetectsMultiColors(kingdomHomeColors, 0.9, 0)
}
