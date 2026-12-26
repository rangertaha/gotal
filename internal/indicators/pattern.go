// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(PATTERN,
		Def{
			ID: "CDL2CROWS", Doc: "Two Crows candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDL2CROWSFn),
		},
		Def{
			ID: "CDL3BLACKCROWS", Doc: "Three Black Crows candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDL3BLACKCROWSFn),
		},
		Def{
			ID: "CDL3INSIDE", Doc: "Three Inside Up/Down candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDL3INSIDEFn),
		},
		Def{
			ID: "CDL3LINESTRIKE", Doc: "Three Line Strike candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDL3LINESTRIKEFn),
		},
		Def{
			ID: "CDL3OUTSIDE", Doc: "Three Outside Up/Down candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDL3OUTSIDEFn),
		},
		Def{
			ID: "CDL3STARSINSOUTH", Doc: "Three Stars in the South candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDL3STARSINSOUTHFn),
		},
		Def{
			ID: "CDL3WHITESOLDIERS", Doc: "Three White Soldiers candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDL3WHITESOLDIERSFn),
		},
		Def{
			ID: "CDLABANDONEDBABY", Doc: "Abandoned Baby candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLABANDONEDBABYFn),
		},
		Def{
			ID: "CDLADVANCEBLOCK", Doc: "Advance Block candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLADVANCEBLOCKFn),
		},
		Def{
			ID: "CDLBELTHOLD", Doc: "Belt-hold candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLBELTHOLDFn),
		},
		Def{
			ID: "CDLBREAKAWAY", Doc: "Breakaway candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLBREAKAWAYFn),
		},
		Def{
			ID: "CDLCLOSINGMARUBOZU", Doc: "Closing Marubozu candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLCLOSINGMARUBOZUFn),
		},
		Def{
			ID: "CDLCONCEALBABYSWALL", Doc: "Concealing Baby Swallow candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLCONCEALBABYSWALLFn),
		},
		Def{
			ID: "CDLCOUNTERATTACK", Doc: "Counterattack candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLCOUNTERATTACKFn),
		},
		Def{
			ID: "CDLDARKCLOUDCOVER", Doc: "Dark Cloud Cover candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLDARKCLOUDCOVERFn),
		},
		Def{
			ID: "CDLDOJI", Doc: "Doji candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLDOJIFn),
		},
		Def{
			ID: "CDLDOJISTAR", Doc: "Doji Star candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLDOJISTARFn),
		},
		Def{
			ID: "CDLDRAGONFLYDOJI", Doc: "Dragonfly Doji candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLDRAGONFLYDOJIFn),
		},
		Def{
			ID: "CDLENGULFING", Doc: "Engulfing candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLENGULFINGFn),
		},
		Def{
			ID: "CDLEVENINGDOJISTAR", Doc: "Evening Doji Star candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLEVENINGDOJISTARFn),
		},
		Def{
			ID: "CDLEVENINGSTAR", Doc: "Evening Star candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLEVENINGSTARFn),
		},
		Def{
			ID: "CDLGAPSIDESIDEWHITE", Doc: "Gap Side-by-Side White candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLGAPSIDESIDEWHITEFn),
		},
		Def{
			ID: "CDLGRAVESTONEDOJI", Doc: "Gravestone Doji candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLGRAVESTONEDOJIFn),
		},
		Def{
			ID: "CDLHAMMER", Doc: "Hammer candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHAMMERFn),
		},
		Def{
			ID: "CDLHANGINGMAN", Doc: "Hanging Man candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHANGINGMANFn),
		},
		Def{
			ID: "CDLHARAMI", Doc: "Harami candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHARAMIFn),
		},
		Def{
			ID: "CDLHARAMICROSS", Doc: "Harami Cross candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHARAMICROSSFn),
		},
		Def{
			ID: "CDLHIGHWAVE", Doc: "High-Wave candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHIGHWAVEFn),
		},
		Def{
			ID: "CDLHIKKAKE", Doc: "Hikkake candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHIKKAKEFn),
		},
		Def{
			ID: "CDLHIKKAKEMOD", Doc: "Hikkake Modified candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHIKKAKEMODFn),
		},
		Def{
			ID: "CDLHOMINGPIGEON", Doc: "Homing Pigeon candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLHOMINGPIGEONFn),
		},
		Def{
			ID: "CDLIDENTICAL3CROWS", Doc: "Identical Three Crows candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLIDENTICAL3CROWSFn),
		},
		Def{
			ID: "CDLINNECK", Doc: "In-Neck candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLINNECKFn),
		},
		Def{
			ID: "CDLINVERTEDHAMMER", Doc: "Inverted Hammer candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLINVERTEDHAMMERFn),
		},
		Def{
			ID: "CDLKICKING", Doc: "Kicking candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLKICKINGFn),
		},
		Def{
			ID: "CDLKICKINGBYLENGTH", Doc: "Kicking by Length candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLKICKINGBYLENGTHFn),
		},
		Def{
			ID: "CDLLADDERBOTTOM", Doc: "Ladder Bottom candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLLADDERBOTTOMFn),
		},
		Def{
			ID: "CDLLONGLEGGEDDOJI", Doc: "Long-Legged Doji candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLLONGLEGGEDDOJIFn),
		},
		Def{
			ID: "CDLLONGLINE", Doc: "Long Line candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLLONGLINEFn),
		},
		Def{
			ID: "CDLMARUBOZU", Doc: "Marubozu candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLMARUBOZUFn),
		},
		Def{
			ID: "CDLMATCHINGLOW", Doc: "Matching Low candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLMATCHINGLOWFn),
		},
		Def{
			ID: "CDLMATHOLD", Doc: "Mat Hold candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLMATHOLDFn),
		},
		Def{
			ID: "CDLMORNINGDOJISTAR", Doc: "Morning Doji Star candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLMORNINGDOJISTARFn),
		},
		Def{
			ID: "CDLMORNINGSTAR", Doc: "Morning Star candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLMORNINGSTARFn),
		},
		Def{
			ID: "CDLONNECK", Doc: "On-Neck candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLONNECKFn),
		},
		Def{
			ID: "CDLPIERCING", Doc: "Piercing candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLPIERCINGFn),
		},
		Def{
			ID: "CDLRICKSHAWMAN", Doc: "Rickshaw Man candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLRICKSHAWMANFn),
		},
		Def{
			ID: "CDLRISEFALL3METHODS", Doc: "Rising/Falling Three Methods candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLRISEFALL3METHODSFn),
		},
		Def{
			ID: "CDLSEPARATINGLINES", Doc: "Separating Lines candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLSEPARATINGLINESFn),
		},
		Def{
			ID: "CDLSHOOTINGSTAR", Doc: "Shooting Star candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLSHOOTINGSTARFn),
		},
		Def{
			ID: "CDLSHORTLINE", Doc: "Short Line candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLSHORTLINEFn),
		},
		Def{
			ID: "CDLSPINNINGTOP", Doc: "Spinning Top candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLSPINNINGTOPFn),
		},
		Def{
			ID: "CDLSTALLEDPATTERN", Doc: "Stalled Pattern candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLSTALLEDPATTERNFn),
		},
		Def{
			ID: "CDLSTICKSANDWICH", Doc: "Stick Sandwich candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLSTICKSANDWICHFn),
		},
		Def{
			ID: "CDLTAKURI", Doc: "Takuri candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLTAKURIFn),
		},
		Def{
			ID: "CDLTASUKIGAP", Doc: "Tasuki Gap candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLTASUKIGAPFn),
		},
		Def{
			ID: "CDLTHRUSTING", Doc: "Thrusting candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLTHRUSTINGFn),
		},
		Def{
			ID: "CDLTRISTAR", Doc: "Tristar candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLTRISTARFn),
		},
		Def{
			ID: "CDLUNIQUE3RIVER", Doc: "Unique Three River candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLUNIQUE3RIVERFn),
		},
		Def{
			ID: "CDLUPSIDEGAP2CROWS", Doc: "Upside Gap Two Crows candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLUPSIDEGAP2CROWSFn),
		},
		Def{
			ID: "CDLXSIDEGAP3METHODS", Doc: "Up/Down-side Gap Three Methods candlestick pattern",
			Series: []string{"open", "high", "low", "close"},
			Run:    pattern(talib.CDLXSIDEGAP3METHODSFn),
		},
	)
}
