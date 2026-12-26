# Indicators

All 333 indicators, by group. `make docs` writes this page.

The input is the series an indicator reads, and the options are listed with their
defaults. All of them have the `name` option too.

## Overlap

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| ALLIGATOR | Bill Williams Alligator: jaw=SMMA(13) lagged 8, teeth=SMMA(8) lagged 5, lips=SMMA(5) lagged 3 of (H+L)/2 | high, low |  |
| ALMA | Arnaud Legoux Moving Average. Gaussian-weighted MA with `offset` (0..1) and `sigma` shape parameters | source | window=9, sigma=6, offset=0.85 |
| BBANDS | Bollinger Bands. Returns upper, middle, lower | source | period=5, nbdevup=2, nbdevdn=2, matype=SMA |
| CAMARILLA | Camarilla Pivot Points using prior bar's HLC. Returns pp, r1..r4, s1..s4 | high, low, close |  |
| CHANDEXIT | Chandelier Exit: ATR-offset trailing stops from rolling high (long) and rolling low (short) | high, low, close | period=22, multiplier=3 |
| CKSP | Chande Kroll Stop. Returns long\_stop = highest(high - mult\*ATR, max\_period) and short\_stop = lowest(low + mult\*ATR, max\_period) | high, low, close | atr_period=10, multiplier=1, max_period=9 |
| CPR | Central Pivot Range using prior bar's HLC. Returns pivot, top central (tc), and bottom central (bc) | high, low, close |  |
| DEMA | Double Exponential Moving Average | source | period=30 |
| DEMARKPIV | DeMark Pivot Points using prior bar's OHLC. Returns pp, r1, s1 | open, high, low, close |  |
| DONCHIAN | Donchian Channels. Returns upper, middle, lower over the look-back period | high, low | period=20 |
| EMA | Exponential Moving Average | source | period=30, alpha=0 |
| FCB | Fractal Chaos Bands: most recent up-fractal high (upper) and down-fractal low (lower), carried forward | high, low |  |
| FIBPIVOTS | Fibonacci Pivot Points using prior bar's HLC. Returns pp, r1..r3, s1..s3 | high, low, close |  |
| FRAMA | Fractal Adaptive Moving Average (Ehlers): EMA whose smoothing constant adapts to the fractal dimension over an even `period` | high, low, close | period=16 |
| FWMA | Fibonacci Weighted MA: weights are F\_2..F\_(p+1), newest weight largest | source | period=10 |
| GAUSSIAN | Ehlers 4-pole Gaussian Filter: sharper roll-off than EMA at the same nominal period | source | period=20 |
| GD | Generalized DEMA: (1+v) \* EMA(real, p) - v \* EMA(EMA(real, p), p). v=0 is the EMA, v=1 is the DEMA | source | period=10, v=0.7 |
| HILO | Gann Hi-Lo activator. Returns hilo (selected MA based on trend) and direction (+1/-1) | high, low, close | high_length=13, low_length=21 |
| HMA | Hull Moving Average (Alan Hull): WMA(2\*WMA(p/2) - WMA(p), √p) | source | period=20 |
| HT_TRENDLINE | Hilbert Transform Instantaneous Trendline | source |  |
| HWMA | Holt-Winters MA: triple-exponential smoothing with level, trend, and acceleration constants | source | na=0.2, nb=0.1, nc=0.1 |
| ICHIMOKU | Ichimoku Cloud. Returns tenkan, kijun, senkou\_a, senkou\_b and chikou, each at the bar it is drawn at. The chikou is a later close, so it has no value for the newest bars or for live ticks | high, low, close | tenkan=9, kijun=26, senkou=52, displacement=26 |
| KAMA | Kaufman Adaptive Moving Average | source | period=30 |
| MA | Moving average of the type matype: SMA, EMA, WMA, DEMA, TEMA, TRIMA, KAMA or T3 | source | period=30, matype=SMA |
| MAMA | MESA Adaptive Moving Average. Returns mama, fama | source | fast_limit=0.5, slow_limit=0.05 |
| MAVP | Moving Average with Variable Period | source, periods | min_period=2, max_period=30, matype=SMA |
| MCGINLEY | McGinley Dynamic: MD[i] = MD[i-1] + (c - MD[i-1]) / (k \* p \* (c/MD[i-1])^4) | source | period=10, k=0.6 |
| MIDPOINT | MidPoint over period: (max+min)/2 | source | period=14 |
| MIDPRICE | MidPoint Price over period (high/low) | high, low | period=14 |
| PWMA | Pascal Weighted MA: weights are binomial coefficients C(p-1, k); central sample carries the heaviest weight | source | period=10 |
| SAR | Parabolic SAR | high, low | acceleration=0.02, maximum=0.2 |
| SAREXT | Extended Parabolic SAR with separate long/short AF. Values are positive when short, TA-Lib returns them negative | high, low | start_value=0, offset_on_reverse=0, acceleration_init_long=0.02, acceleration_long=0.02, acceleration_max_long=0.2, acceleration_init_short=0.02, acceleration_short=0.02, acceleration_max_short=0.2 |
| SINWMA | Sine Weighted MA: weights w[k] = sin((k+1)·π / (p+1)), centred bell-shape | source | period=14 |
| SMA | Simple Moving Average | source | period=30 |
| SMMA | Smoothed Moving Average (a.k.a. Wilder's RMA): (prev\*(p-1)+curr)/p, seeded with the SMA of the first p bars | source | period=14 |
| SSF | Ehlers Super Smoother Filter (2-pole Butterworth). Sharper roll-off than EMA at the same period | source | period=10 |
| SUPERTREND | SuperTrend, a stop that follows the trend at a multiple of the ATR. The direction is 1 when it is up and -1 when it is down | high, low, close | period=10, multiplier=3 |
| SWMA | Symmetric Weighted MA: classic 4-bar [1,2,2,1]/6 filter | source |  |
| T3 | Tillson T3 | source | period=5, v_factor=0.7 |
| TEMA | Triple Exponential Moving Average | source | period=30 |
| TRIMA | Triangular Moving Average | source | period=30 |
| VIDYA | Variable Index Dynamic Average: EMA whose smoothing is scaled by \|CMO\|/100 over `cmo\_period` | source | period=14, cmo_period=9 |
| VSTOP | Volatility Stop: ATR-based trailing stop. Returns stop price and direction (+1/-1) | high, low, close | period=20, multiplier=2 |
| WMA | Weighted Moving Average | source | period=30 |
| WOODIE | Woodie Pivot Points using prior bar's HLC. Returns pp, r1, r2, s1, s2 | high, low, close |  |
| ZLEMA | Zero-Lag EMA (Ehlers): EMA of price pre-de-lagged by ⌊(p-1)/2⌋ samples | source | period=20 |
| ZLHMA | Zero-Lag Hull MA: HMA computed on a de-lagged source (src[i] = 2\*real[i] - real[i-(p-1)/2]) | source | period=20 |

## Momentum

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| ADX | Average Directional Movement Index | high, low, close | period=14 |
| ADXR | Average Directional Movement Index Rating | high, low, close | period=14 |
| AO | Awesome Oscillator: SMA((H+L)/2, 5) − SMA((H+L)/2, 34) | high, low |  |
| AOACC | Bill Williams' Acceleration/Deceleration: AO - SMA(AO, 5) | high, low |  |
| APO | Absolute Price Oscillator | source | fast_period=12, slow_period=26, matype=SMA |
| AROON | Aroon up/down. Returns down, up | high, low | period=14 |
| AROONOSC | Aroon Oscillator | high, low | period=14 |
| BBP | Bollinger %B: (close - lower) / (upper - lower) | source | period=20, nbdevup=2, nbdevdn=2 |
| BBPSIGNAL | Bollinger %B with an EMA-smoothed signal line | source | period=20, nbdevup=2, nbdevdn=2, signal_period=9 |
| BIAS | Bias: 100 \* (close - SMA(close, p)) / SMA(close, p) | source | period=26 |
| BOP | Balance of Power | open, high, low, close |  |
| BRAR | BRAR. Returns AR (open vs range) and BR (prior close vs range) over `period` bars | open, high, low, close | period=26 |
| CCI | Commodity Channel Index | high, low, close | period=14 |
| CFO | Chande Forecast Oscillator: 100 \* (real - TSF(real, p)) / real | source | period=9 |
| CMO | Chande Momentum Oscillator | source | period=14 |
| COPPOCK | Coppock Curve: WMA(ROC(c, long) + ROC(c, short), wma\_period). Defaults 14/11/10 | source | long_period=14, short_period=11, wma_period=10 |
| CRSI | Connors RSI = (RSI(close, rsi\_period) + RSI(streak, streak\_period) + percent\_rank(ROC, rank\_period)) / 3 | source | rsi_period=3, streak_period=2, rank_period=100 |
| CTI | Correlation Trend Indicator: rolling Pearson correlation of price vs a linear time index over p bars | source | period=12 |
| DEM | DeMarker: SMA(demax, p) / (SMA(demax, p) + SMA(demin, p)) where demax = max(Δhigh, 0), demin = max(-Δlow, 0) | high, low | period=14 |
| DONCHIANPCT | Donchian %B: (close - lower) / (upper - lower) over `period` bars | high, low, close | period=20 |
| DPO | Detrended Price Oscillator: close[i - (p/2+1)] - SMA(close, p)[i] | source | period=20 |
| DX | Directional Movement Index | high, low, close | period=14 |
| EMADIFF | EMA(real, fast) - EMA(real, slow). The MACD line absent the signal smoothing | source | fast_period=12, slow_period=26 |
| ER | Kaufman Efficiency Ratio: \|close - close[-p]\| / SUM(\|Δclose\|, p). Range [0,1] | source | period=10 |
| ERI | Elder Ray Index. Returns bull = high - EMA(close,p) and bear = low - EMA(close,p) | high, low, close | period=13 |
| FISHER | Ehlers Fisher Transform of (H+L)/2. Returns fisher and a one-bar lagged signal series | high, low | period=9 |
| GATOR | Gator Oscillator (Bill Williams): upper = \|jaw - teeth\|, lower = -\|teeth - lips\| | high, low |  |
| IFISHER | Inverse Fisher Transform of a signal. Returns tanh(amplitude \* source), from -1 to 1. It is often run on (RSI-50)\*0.1 | source | amplitude=1 |
| INERTIA | Inertia: linear regression smoothing of RVI over `regression\_period` | open, high, low, close | rvi_period=14, regression_period=20 |
| KCB | Keltner %B: (close - lower\_kc) / (upper\_kc - lower\_kc) | high, low, close | period=20, multiplier=2 |
| KDJ | KDJ stochastic. Returns k, d, j series. K and D are 2/3-1/3 smoothings of the raw stochastic; J = 3K - 2D | high, low, close | period=9 |
| KST | Know Sure Thing: weighted sum of four ROC SMAs plus an SMA-smoothed signal | source | roc1=10, roc2=15, roc3=20, roc4=30, sma1=10, sma2=10, sma3=10, sma4=15, signal_period=9 |
| MACD | MACD. Returns macd, signal, histogram | source | fast_period=12, slow_period=26, signal_period=9 |
| MACDEXT | MACDEXT with controllable MA kinds | source | fast_period=12, fast_matype=SMA, slow_period=26, slow_matype=SMA, signal_period=9, signal_matype=SMA |
| MACDFIX | MACDFIX (fast=12, slow=26 fixed) | source | signal_period=9 |
| MACDHIST | Only the histogram of the MACD (macd - signal) | source | fast_period=12, slow_period=26, signal_period=9 |
| MACDPCT | MACD divided by close in percent: 100 \* MACD / close | source | fast_period=12, slow_period=26, signal_period=9 |
| MACDV | MACD-V: (EMA(close, fast) - EMA(close, slow)) / ATR(slow) \* 100. Returns macd\_v, signal, histogram | high, low, close | fast_period=12, slow_period=26, signal_period=9 |
| MACDZL | Zero-Lag MACD: ZLEMA(fast) - ZLEMA(slow), with ZLEMA signal and histogram | source | fast_period=12, slow_period=26, signal_period=9 |
| MACDZLHIST | Zero-Lag MACD histogram only (zl\_macd - zl\_signal) | source | fast_period=12, slow_period=26, signal_period=9 |
| MANSFIELD | Mansfield Relative Strength: 100 \* (a/b - SMA(a/b, p)) / SMA(a/b, p). Compares asset `a` to benchmark `b` | source1, source2 | period=52 |
| MFI | Money Flow Index | high, low, close, volume | period=14 |
| MINUS_DI | Minus Directional Indicator | high, low, close | period=14 |
| MINUS_DM | Minus Directional Movement | high, low | period=14 |
| MOM | Momentum | source | period=10 |
| PGO | Pretty Good Oscillator: (close - SMA(close,p)) / EMA(TR, p) | high, low, close | period=14 |
| PLUS_DI | Plus Directional Indicator | high, low, close | period=14 |
| PLUS_DM | Plus Directional Movement | high, low | period=14 |
| PPO | Percentage Price Oscillator | source | fast_period=12, slow_period=26, matype=SMA |
| PSL | Psychological Line: 100 \* (count of up bars over the last p bars) / p | source | period=12 |
| PWO | Percent Williams Oscillator: 100 \* (WMA(real, fast) - WMA(real, slow)) / WMA(real, slow) | source | fast_period=13, slow_period=34 |
| QQE | Quantitative Qualitative Estimation (simplified). Returns rsi\_ma (EMA of RSI) and dar (dynamic ATR-of-RSI band) | source | period=14, smooth=5, factor=4.236 |
| REFLEX | Ehlers Reflex: SSF-prefiltered mean-reversion oscillator | source | period=20 |
| RMI | Relative Momentum Index: RSI variant comparing close to close[t-momentum] with Wilder smoothing | source | period=14, momentum=4 |
| ROC | Rate of change | source | period=10 |
| ROCP | Rate of change Percentage | source | period=10 |
| ROCR | Rate of change Ratio | source | period=10 |
| ROCR100 | Rate of change Ratio (×100) | source | period=10 |
| ROCS | Smoothed ROC: SMA(ROC(real, period), smooth) | source | period=10, smooth=10 |
| RSI | Relative Strength Index | source | period=14 |
| RSISMOOTH | EMA-smoothed RSI: EMA(RSI(close, rsi\_period), smooth\_period) | source | rsi_period=14, smooth_period=5 |
| RVI | Relative Vigor Index. Returns rvi and a 4-bar SWMA signal | open, high, low, close | period=10 |
| SMI | Stochastic Momentum Index. Returns smi and an EMA-smoothed signal | high, low, close | length=10, smooth_period=3, signal_period=3 |
| SQUEEZE | LazyBear Squeeze Momentum. Returns squeeze (1 when Bollinger inside Keltner) and momentum (LINEARREG of detrended price) | high, low, close | bb_length=20, bb_mult=2, kc_length=20, kc_mult=1.5, mom_length=12 |
| SQUEEZEPRO | TTM Squeeze Pro. Tracks Bollinger-inside-Keltner compression at 3 KC widths plus the LINEARREG momentum series | high, low, close | bb_length=20, bb_mult=2, kc_length=20, kc_mult_low=2, kc_mult_mid=1.5, kc_mult_high=1, mom_length=12 |
| STC | Schaff Trend Cycle: double-stochastic of MACD. Defaults fast=23, slow=50, cycle=10, factor=0.5 | source | fast_period=23, slow_period=50, cycle=10, factor=0.5 |
| STOCH | Stochastic Oscillator (slow). Returns k, d | high, low, close | fast_k_period=5, slow_k_period=3, slow_k_matype=SMA, slow_d_period=3, slow_d_matype=SMA |
| STOCHDIFF | Stochastic spread: slow K - slow D (SMA-smoothed) over the configured periods | high, low, close | fast_k_period=14, slow_k_period=3, slow_d_period=3 |
| STOCHF | Stochastic Fast. Returns k, d | high, low, close | fast_k_period=5, fast_d_period=3, fast_d_matype=SMA |
| STOCHRSI | Stochastic RSI | source | period=14, fast_k_period=5, fast_d_period=3, fast_d_matype=SMA |
| SWINGINDEX | Wilder Swing Index (simplified, no limit-move scaling): 50 \* Δclose-style numerator / max(\|h - c[-1]\|, \|l - c[-1]\|) | open, high, low, close |  |
| TDI | Trader's Dynamic Index. Returns rsi (raw), mab, mbl, upper, middle, lower bands of RSI | source | rsi_period=13, mab_period=2, mbl_period=7, band_period=34, dev_mult=1.6185 |
| TII | Trend Intensity Index: 100 \* SUM(positive deviations) / (SUM(positive) + SUM(negative)) over (sma\_period, sum\_period) | source | sma_period=60, sum_period=30 |
| TRENDFLEX | Ehlers TrendFlex: SSF-prefiltered slope normalised by its rolling RMS | source | period=20 |
| TRIX | 1-day ROC of triple-smoothed EMA | source | period=30 |
| TSI | True Strength Index. Returns tsi and an EMA-smoothed signal | source | long_period=25, short_period=13, signal_period=13 |
| ULTOSC | Ultimate Oscillator | high, low, close | period1=7, period2=14, period3=28 |
| VORTEX | Vortex Indicator: VI+ and VI− over the look-back period | high, low, close | period=14 |
| VORTEXDIFF | Vortex spread: VI+ - VI- over `period` bars | high, low, close | period=14 |
| WILLR | Williams' %R | high, low, close | period=14 |
| WMADIFF | WMA(real, fast) - WMA(real, slow). WMA-based MACD-line analogue | source | fast_period=12, slow_period=26 |
| WT | LazyBear Wave Trend Oscillator. Returns wt1 and wt2 (SMA(wt1, 4)) | high, low, close | n1=10, n2=21 |

## Trend

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| CSI | Commodity Selection Index (simplified): scalar \* ADXR(period) \* ATR(period). Use scalar to apply Wilder's V/√M / (150 + COMM) externally | high, low, close | period=14, scalar=1 |
| DECAY | Linear decay: out[i] = max(real[i], out[i-1] - 1/period, 0). Useful for fading triggers | source | period=5 |
| DECREASING | Boolean (1/0) — close[i] &lt; close[i-period] | source | period=1 |
| FRACTAL | Bill Williams Fractals. Returns up and down, 1 for the middle bar of a 5 bar fractal and 0 for others. It is only known two bars later, so there is no value for the last two bars or for live ticks | high, low |  |
| INCREASING | Boolean (1/0) — close[i] > close[i-period] | source | period=1 |
| TRENDSCORE | Sum over the last `period` bars of sign(Δclose). Range [-period, +period] | source | period=14 |
| TTMTREND | TTM Trend bar: +1 if close > SMA((H+L)/2, period), else -1 | high, low, close | period=6 |
| VHF | Vertical Horizontal Filter: (HHV(close,p) - LLV(close,p)) / SUM(\|Δclose\|, p) | source | period=28 |

## Volatility

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| ABERRATION | Aberration: ATR bands around SMA(HLC3). Returns upper, middle, lower | high, low, close | length=5, atr_length=15, atr_mult=1 |
| ACCBANDS | Acceleration Bands. Returns upper, middle, lower SMA over `period` bars | high, low, close | period=20 |
| ATR | Average True Range | high, low, close | period=14 |
| ATRBANDS | ATR Bands: SMA(close, p) ± mult \* ATR(h,l,c, p). Returns upper, middle, lower | high, low, close | period=14, multiplier=2 |
| BBSQUEEZE | Boolean (1/0): 1 when the current Bollinger Bandwidth is at the lowest in the last `lookback` bars | source | period=20, dev=2, lookback=120 |
| BBW | Bollinger Bandwidth (%): 100 \* (upper - lower) / middle | source | period=20, nbdevup=2, nbdevdn=2 |
| CHAIKINVOL | Chaikin Volatility: 100 \* ROC(EMA(H-L, ema\_period), roc\_period) | high, low | ema_period=10, roc_period=10 |
| CHOP | Choppiness Index: 100 \* log10(SUM(TR,p) / (HHV(high,p) - LLV(low,p))) / log10(p) | high, low, close | period=14 |
| EMAENV | EMA-based Envelope: EMA(close, p) \* (1 ± pct/100). Returns upper, middle, lower | source | period=20, percent=2.5 |
| ENVELOPE | Moving Average Envelope: SMA(close, p) \* (1 ± pct/100). Returns upper, middle, lower | source | period=20, percent=2.5 |
| GARCH | GARCH(1,1) volatility: fits omega, alpha and beta to the log returns, and returns the conditional standard deviation and variance of each bar. The fit uses the whole series, so early bars depend on later ones | source | max_iter=200 |
| HWC | Holt-Winters Channel: HWMA mid ± scalar \* STDDEV(close - HWMA, channel\_period). Returns upper, middle, lower | source | na=0.2, nb=0.1, nc=0.1, channel_period=20, scalar=1 |
| KC | Keltner Channels: EMA(close, p) ± mult \* ATR(h,l,c, p). Returns upper, middle, lower | high, low, close | period=20, multiplier=2 |
| MASSI | Mass Index: rolling sum of EMA9(H-L)/EMA9(EMA9(H-L)) over `period` bars | high, low | period=25 |
| NATR | Normalized Average True Range | high, low, close | period=14 |
| PDIST | Price Distance: 2\*(high - low) - \|close - open\| + \|open - close[-1]\| | open, high, low, close |  |
| RANGEPCT | Bar range as a percentage of close: 100 \* (high - low) / close | high, low, close |  |
| RATRPCT | TR / ATR(h,l,c, period). >1 means today's true range is larger than the recent average | high, low, close | period=14 |
| THERMO | Elder Thermometer: max(\|Δhigh\|, \|Δlow\|) and its EMA-smoothed value | high, low | period=20 |
| TRANGE | True Range | high, low, close |  |
| TRANGESMOOTH | EMA-smoothed True Range over `period` bars | high, low, close | period=14 |
| TRPCT | True Range as a percentage of close: 100 \* TR / close | high, low, close |  |
| ULCER | Ulcer Index: sqrt(SUM(drawdown^2, p) / p) where drawdown = 100\*(close - max(close,p))/max(close,p) | source | period=14 |
| WMAENV | WMA-based envelope: WMA(close, p) \* (1 ± pct/100). Returns upper, middle, lower | source | period=20, percent=2.5 |

## Volume

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| AD | Chaikin A/D Line | high, low, close, volume |  |
| ADOSC | Chaikin A/D Oscillator | high, low, close, volume | fast_period=3, slow_period=10 |
| ADPCT | Period-over-period percent change of the AD line: 100 \* (AD - AD[-p]) / \|AD[-p]\| | high, low, close, volume | period=10 |
| ADSMOOTH | EMA-smoothed Accumulation/Distribution line | high, low, close, volume | period=14 |
| ADZSCORE | Rolling Z-score of the Accumulation/Distribution line | high, low, close, volume | period=30 |
| AOBV | Accumulation OBV: fast/slow EMAs over OBV for crossover signals | source, volume | fast_period=4, slow_period=12 |
| CMF | Chaikin Money Flow: SUM(money\_flow\_volume, p) / SUM(volume, p), where money\_flow\_volume = ((c-l)-(h-c))/(h-l) \* volume | high, low, close, volume | period=20 |
| CMFSIGNAL | Chaikin Money Flow with an EMA-smoothed signal line | high, low, close, volume | period=20, signal_period=9 |
| CVD | Cumulative Volume Delta (close-tick approximation): cumulative sign(close - prev\_close) \* volume | close, volume |  |
| EFI | Elder's Force Index: EMA((c - c[-1]) \* volume, period). Default period 13 | close, volume | period=13 |
| EOM | Ease of Movement: SMA( ((h+l)/2 - prev(h+l)/2) / ((volume/divisor)/(h-l)), period ) | high, low, volume | period=14, divisor=1e+08 |
| FVE | Finite Volume Element: directional volume index using a STDDEV-based intraday cutoff | high, low, close, volume | period=22, factor=0.3 |
| KVO | Klinger Volume Oscillator: EMA(volume\_force, fast) - EMA(volume\_force, slow). Returns kvo and an EMA-smoothed signal | high, low, close, volume | fast_period=34, slow_period=55, signal_period=13 |
| KVOPCT | KVO normalised: 100 \* KVO / SMA(\|KVO\|, slow\_period). Comparable across instruments | high, low, close, volume | fast_period=34, slow_period=55, signal_period=13 |
| MFISMOOTH | EMA-smoothed Money Flow Index | high, low, close, volume | mfi_period=14, smooth_period=5 |
| MFV | Per-bar Money Flow Volume: ((c-l) - (h-c)) / (h-l) \* volume | high, low, close, volume |  |
| NVI | Negative Volume Index. Starts at 1000; updates only on bars where volume falls vs the previous bar | close, volume |  |
| OBV | On Balance Volume | source, volume |  |
| OBVSIGNAL | On-Balance Volume with an EMA-smoothed signal line | source, volume | signal_period=9 |
| OBVSMOOTH | EMA-smoothed On-Balance Volume | source, volume | period=21 |
| OBVZSCORE | Rolling Z-score of On-Balance Volume | source, volume | period=30 |
| PVI | Positive Volume Index. Starts at 1000; updates only on bars where volume rises vs the previous bar | close, volume |  |
| PVR | Price Volume Rank: 1 (close↑ vol↑), 2 (close↑ vol↓), 3 (close↓ vol↑), 4 (close↓ vol↓) | close, volume |  |
| PVT | Price Volume Trend (cumulative): pvt[i] = pvt[i-1] + volume[i] \* (close[i] - close[i-1]) / close[i-1] | close, volume |  |
| TMF | Twiggs Money Flow: EMA(volume \* money\_flow\_multiplier with prior-close trueHigh/Low) / EMA(volume) | high, low, close, volume | period=21 |
| TVI | Trade Volume Index: cumulative sign(Δclose vs ±min\_tick) \* volume | close, volume | min_tick=0.5 |
| VO | Volume Oscillator: 100 \* (EMA(vol, fast) - EMA(vol, slow)) / EMA(vol, slow) | volume | fast_period=14, slow_period=28 |
| VOLRATIO | Volume Ratio: volume[i] / SMA(volume, period). >1 means above-average volume | source | period=20 |
| VWAP | Cumulative Volume Weighted Average Price using HLC3 typical price. It starts at the first bar, not at the start of each session | high, low, close, volume |  |
| VWAPANCH | Anchored VWAP that resets every `anchor\_bars` bars (e.g. 390 for US equities daily session of 1m bars) | high, low, close, volume | anchor_bars=390 |
| VWAPPCT | Percentage deviation of close from the cumulative VWAP: 100 \* (close - VWAP) / VWAP | high, low, close, volume |  |
| VWMA | Volume Weighted Moving Average: SUM(real\*volume, p) / SUM(volume, p) | source, volume | period=20 |
| WAD | Williams Accumulation/Distribution: cumulative sum of price action vs the prior close's true high/low | high, low, close |  |

## Cycle

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| CYBERCYCLE | Ehlers Cyber Cycle: dominant cycle component of a smoothed price series | source | alpha=0.07 |
| DECYCLER | Ehlers High-Pass Decycler: low-pass component (real - HP). Removes cycles shorter than `period` | source | period=50 |
| HT_DCPERIOD | Hilbert Transform Dominant Cycle Period | source |  |
| HT_DCPHASE | Hilbert Transform Dominant Cycle Phase | source |  |
| HT_PHASOR | Hilbert Transform Phasor (in\_phase, quadrature) | source |  |
| HT_SINE | Hilbert Transform SineWave (sine, lead\_sine) | source |  |
| HT_TRENDMODE | Hilbert Transform trend/cycle mode | source |  |

## Pattern

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| CDL2CROWS | Two Crows candlestick pattern | open, high, low, close |  |
| CDL3BLACKCROWS | Three Black Crows candlestick pattern | open, high, low, close |  |
| CDL3INSIDE | Three Inside Up/Down candlestick pattern | open, high, low, close |  |
| CDL3LINESTRIKE | Three Line Strike candlestick pattern | open, high, low, close |  |
| CDL3OUTSIDE | Three Outside Up/Down candlestick pattern | open, high, low, close |  |
| CDL3STARSINSOUTH | Three Stars in the South candlestick pattern | open, high, low, close |  |
| CDL3WHITESOLDIERS | Three White Soldiers candlestick pattern | open, high, low, close |  |
| CDLABANDONEDBABY | Abandoned Baby candlestick pattern | open, high, low, close |  |
| CDLADVANCEBLOCK | Advance Block candlestick pattern | open, high, low, close |  |
| CDLBELTHOLD | Belt-hold candlestick pattern | open, high, low, close |  |
| CDLBREAKAWAY | Breakaway candlestick pattern | open, high, low, close |  |
| CDLCLOSINGMARUBOZU | Closing Marubozu candlestick pattern | open, high, low, close |  |
| CDLCONCEALBABYSWALL | Concealing Baby Swallow candlestick pattern | open, high, low, close |  |
| CDLCOUNTERATTACK | Counterattack candlestick pattern | open, high, low, close |  |
| CDLDARKCLOUDCOVER | Dark Cloud Cover candlestick pattern | open, high, low, close |  |
| CDLDOJI | Doji candlestick pattern | open, high, low, close |  |
| CDLDOJISTAR | Doji Star candlestick pattern | open, high, low, close |  |
| CDLDRAGONFLYDOJI | Dragonfly Doji candlestick pattern | open, high, low, close |  |
| CDLENGULFING | Engulfing candlestick pattern | open, high, low, close |  |
| CDLEVENINGDOJISTAR | Evening Doji Star candlestick pattern | open, high, low, close |  |
| CDLEVENINGSTAR | Evening Star candlestick pattern | open, high, low, close |  |
| CDLGAPSIDESIDEWHITE | Gap Side-by-Side White candlestick pattern | open, high, low, close |  |
| CDLGRAVESTONEDOJI | Gravestone Doji candlestick pattern | open, high, low, close |  |
| CDLHAMMER | Hammer candlestick pattern | open, high, low, close |  |
| CDLHANGINGMAN | Hanging Man candlestick pattern | open, high, low, close |  |
| CDLHARAMI | Harami candlestick pattern | open, high, low, close |  |
| CDLHARAMICROSS | Harami Cross candlestick pattern | open, high, low, close |  |
| CDLHIGHWAVE | High-Wave candlestick pattern | open, high, low, close |  |
| CDLHIKKAKE | Hikkake candlestick pattern | open, high, low, close |  |
| CDLHIKKAKEMOD | Hikkake Modified candlestick pattern | open, high, low, close |  |
| CDLHOMINGPIGEON | Homing Pigeon candlestick pattern | open, high, low, close |  |
| CDLIDENTICAL3CROWS | Identical Three Crows candlestick pattern | open, high, low, close |  |
| CDLINNECK | In-Neck candlestick pattern | open, high, low, close |  |
| CDLINVERTEDHAMMER | Inverted Hammer candlestick pattern | open, high, low, close |  |
| CDLKICKING | Kicking candlestick pattern | open, high, low, close |  |
| CDLKICKINGBYLENGTH | Kicking by Length candlestick pattern | open, high, low, close |  |
| CDLLADDERBOTTOM | Ladder Bottom candlestick pattern | open, high, low, close |  |
| CDLLONGLEGGEDDOJI | Long-Legged Doji candlestick pattern | open, high, low, close |  |
| CDLLONGLINE | Long Line candlestick pattern | open, high, low, close |  |
| CDLMARUBOZU | Marubozu candlestick pattern | open, high, low, close |  |
| CDLMATCHINGLOW | Matching Low candlestick pattern | open, high, low, close |  |
| CDLMATHOLD | Mat Hold candlestick pattern | open, high, low, close |  |
| CDLMORNINGDOJISTAR | Morning Doji Star candlestick pattern | open, high, low, close |  |
| CDLMORNINGSTAR | Morning Star candlestick pattern | open, high, low, close |  |
| CDLONNECK | On-Neck candlestick pattern | open, high, low, close |  |
| CDLPIERCING | Piercing candlestick pattern | open, high, low, close |  |
| CDLRICKSHAWMAN | Rickshaw Man candlestick pattern | open, high, low, close |  |
| CDLRISEFALL3METHODS | Rising/Falling Three Methods candlestick pattern | open, high, low, close |  |
| CDLSEPARATINGLINES | Separating Lines candlestick pattern | open, high, low, close |  |
| CDLSHOOTINGSTAR | Shooting Star candlestick pattern | open, high, low, close |  |
| CDLSHORTLINE | Short Line candlestick pattern | open, high, low, close |  |
| CDLSPINNINGTOP | Spinning Top candlestick pattern | open, high, low, close |  |
| CDLSTALLEDPATTERN | Stalled Pattern candlestick pattern | open, high, low, close |  |
| CDLSTICKSANDWICH | Stick Sandwich candlestick pattern | open, high, low, close |  |
| CDLTAKURI | Takuri candlestick pattern | open, high, low, close |  |
| CDLTASUKIGAP | Tasuki Gap candlestick pattern | open, high, low, close |  |
| CDLTHRUSTING | Thrusting candlestick pattern | open, high, low, close |  |
| CDLTRISTAR | Tristar candlestick pattern | open, high, low, close |  |
| CDLUNIQUE3RIVER | Unique Three River candlestick pattern | open, high, low, close |  |
| CDLUPSIDEGAP2CROWS | Upside Gap Two Crows candlestick pattern | open, high, low, close |  |
| CDLXSIDEGAP3METHODS | Up/Down-side Gap Three Methods candlestick pattern | open, high, low, close |  |

## Price

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| AVGPRICE | (open+high+low+close)/4 | open, high, low, close |  |
| HEIKINASHI | Heikin-Ashi candles. Returns ha\_open, ha\_high, ha\_low, ha\_close | open, high, low, close |  |
| HLC3 | Typical Price: (high + low + close) / 3 | high, low, close |  |
| MEDPRICE | (high+low)/2 | high, low |  |
| MEDSMOOTH | EMA-smoothed Median Price (h+l)/2 over `period` bars | high, low | period=14 |
| OHLC4 | OHLC Average: (open + high + low + close) / 4 | open, high, low, close |  |
| TPSMOOTH | EMA of Typical Price (HLC3) | high, low, close | period=14 |
| TYPPRICE | (high+low+close)/3 | high, low, close |  |
| WCLPRICE | (high+low+2\*close)/4 | high, low, close |  |
| WCPSMOOTH | EMA-smoothed Weighted Close Price (h+l+2c)/4 | high, low, close | period=14 |

## Statistic

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| BETA | Beta | source1, source2 | period=5 |
| BSTS | Structural time series with a local linear trend, fitted with a Kalman filter. Returns the level and slope of each bar. The fit uses the whole series, so early bars depend on later ones | source | max_iter=200 |
| CORREL | Pearson's correlation | source1, source2 | period=30 |
| ENTROPY | Shannon entropy (natural log) of the sliding window normalised to a probability distribution. Negative or zero values contribute nothing | source | period=10 |
| HMM | Hidden Markov model of the log returns. Returns the most likely state of each bar, 0 has the lowest mean return. The fit uses the whole series, so early bars depend on later ones | source | num_states=2, max_iter=15 |
| KURTOSIS | Rolling sample excess kurtosis over `period` bars: m4/m2² - 3 | source | period=30 |
| LINEARREG | Linear Regression | source | period=14 |
| LINEARREG_ANGLE | Linear Regression Angle (deg) | source | period=14 |
| LINEARREG_INTERCEPT | Linear Regression Intercept | source | period=14 |
| LINEARREG_SLOPE | Linear Regression Slope | source | period=14 |
| LINREGRESID | Residuals from a rolling linear regression: real - LINREG(real, p) | source | period=20 |
| LOGRET | Natural log return: ln(real[i] / real[i-period]) | source | period=1 |
| MAD | Mean Absolute Deviation around the rolling mean over `period` bars | source | period=30 |
| MEDIAN | Rolling median over `period` bars | source | period=30 |
| PCTRET | Percent return: 100 \* (real[i] - real[i-period]) / real[i-period] | source | period=1 |
| QUANTILE | Rolling quantile q, from 0 to 1, with linear interpolation | source | period=30, q=0.5 |
| RETZSCORE | Rolling Z-score of one-bar percent returns | source | period=30 |
| SKEW | Rolling sample skewness over `period` bars: m3 / m2^(3/2) | source | period=30 |
| SLOPEPCT | 100 \* LINREG slope / LINREG value over `period` bars. Comparable across instruments | source | period=20 |
| STDDEV | Standard deviation | source | period=5, nbdev=1 |
| TSF | Time Series Forecast | source | period=14 |
| VARIANCE | Variance | source | period=5 |
| ZSCORE | Rolling Z-score: (real - SMA(real,p)) / STDDEV(real,p) | source | period=30 |

## Mathop

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| ADD | Vector Add (a + b) | source1, source2 |  |
| DIV | Vector Div (a / b) | source1, source2 |  |
| MAX | Rolling maximum | source | period=30 |
| MAXINDEX | Index of rolling maximum | source | period=30 |
| MIN | Rolling minimum | source | period=30 |
| MININDEX | Index of rolling minimum | source | period=30 |
| MINMAX | Rolling min and max. Returns min, max | source | period=30 |
| MINMAXINDEX | Indices of rolling min and max | source | period=30 |
| MULT | Vector Mult (a \* b) | source1, source2 |  |
| SUB | Vector Sub (a - b) | source1, source2 |  |
| SUMWINDOW | Rolling sum (TA-Lib SUM) | source | period=30 |

## Mathtransform

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| ACOS | Vector Trigonometric ACos | source |  |
| ASIN | Vector Trigonometric ASin | source |  |
| ATAN | Vector Trigonometric ATan | source |  |
| CEIL | Vector Ceil | source |  |
| COS | Vector Trigonometric Cos | source |  |
| COSH | Vector Trigonometric Cosh | source |  |
| EXP | Vector Arithmetic Exp | source |  |
| FLOOR | Vector Floor | source |  |
| LN | Vector Log Natural | source |  |
| LOG10 | Vector Log10 | source |  |
| SIN | Vector Trigonometric Sin | source |  |
| SINH | Vector Trigonometric Sinh | source |  |
| SQRT | Vector Square Root | source |  |
| TAN | Vector Trigonometric Tan | source |  |
| TANH | Vector Trigonometric Tanh | source |  |

## Signal

| Id | Description | Input | Options |
| --- | --- | --- | --- |
| ADXSIGNAL | 100 when the ADX rises above upper and a trend starts, -100 when it falls below lower and the trend is over | high, low, close | period=14, upper=25, lower=20 |
| CCISIGNAL | Buy when the CCI falls below lower, sell when it rises above upper | high, low, close | period=14, upper=100, lower=-100 |
| CMOSIGNAL | Buy when the CMO gets positive, sell when it gets negative | source | period=14 |
| MACDSIGNAL_CROSS | Buy when the MACD rises above its signal line, sell when it falls below | source | fast_period=12, slow_period=26, signal_period=9 |
| MFISIGNAL | Buy when the MFI falls below lower, sell when it rises above upper | high, low, close, volume | period=14, upper=80, lower=20 |
| MOMSIGNAL | Buy when the momentum gets positive, sell when it gets negative | source | period=10 |
| PPOSIGNAL | Buy when the PPO gets positive, sell when it gets negative | source | fast_period=12, slow_period=26, matype=SMA |
| ROCSIGNAL | Buy when the rate of change gets positive, sell when it gets negative | source | period=10 |
| RSISIGNAL | Buy when the RSI falls below lower, sell when it rises above upper | source | period=14, upper=70, lower=30 |
| STOCHSIGNAL | Buy when %K of the stochastic rises above %D, sell when it falls below | high, low, close | fast_k_period=5, slow_k_period=3, slow_k_matype=SMA, slow_d_period=3, slow_d_matype=SMA |
| TRIXSIGNAL | Buy when the TRIX gets positive, sell when it gets negative | source | period=30 |
| WILLRSIGNAL | Buy when Williams %R falls below lower, sell when it rises above upper | high, low, close | period=14, upper=-20, lower=-80 |
