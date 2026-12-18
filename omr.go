package main
import (
    "fmt"
    "net"
	"os"
	"time"
	"github.com/Mikhail-go/mbus"
)
	type Sdfom []string //тип данных для сохранения в файле
	type Pnb struct {	//тип данных параметров ОМ310
		Pn string 	//имя параметра	
		Pl uint16	//граница минимум
		Ph uint16	// и максимум
	}

    type Rpoint struct {	//тип данных мониторинга
		Tr time.Duration	//момент времени (nsec от старта)
		Dr [3][5][3]uint16 //сырые данные токов, напряжений, мощностей
	}
    type Dattim struct {	//тип данных макс./мин. за всё время мониторинга
		D [3][5][]uint16 //данные IUP ([3][5][] ток, напряжение, мощность)
		T [3][5][]time.Duration //относительные моменты времени их регистрации
	}
    var Rp Rpoint
    var Max = Dattim {[3][5][]uint16{{{0,0,0}, {0,0,0}, {0,0,0}, {0}, {0}},
			  {{0,0,0}, {0,0,0}, {0}, {0}, {0}},
			  {{0,0,0}, {0}, {0}, {0}, {0,0,0}}},
			[3][5][]time.Duration{{{0,0,0}, {0,0,0}, {0,0,0}, {0}, {0}},
			 {{0,0,0}, {0,0,0}, {0}, {0}, {0}},
			 {{0,0,0}, {0}, {0}, {0}, {0, 0, 0}}}}

	var Min = Dattim {[3][5][]uint16{{{65000,65000,65000}, {65000,65000,65000}, {65000,65000,65000}, {65000}, {65000}},
			  {{65000,65000,65000}, {65000,65000,65000}, {65000}, {65000}, {65000}},
			  {{65000,65000,65000}, {65000}, {65000}, {65000}, {65000,65000,65000}}},
			[3][5][]time.Duration{{{0,0,0}, {0,0,0}, {0,0,0}, {0}, {0}},
			 {{0,0,0}, {0,0,0}, {0}, {0}, {0}},
			 {{0,0,0}, {0}, {0}, {0}, {0, 0, 0}}}}
 	//var Rps  []Rpoint	//срез для накопления данных
	var Fdiup = [][]float64 {{1./10., 1./10., 1./10., 1./10., 1./10.},	//делитель для токов (a)
				  {1., 1., 1., 1., 1.},		//напряжений (в)
				  {1./100., 1./100., 1./100., 1./100., 1./1000.}} //мощностей (квт/ква), косинус фи (1000)
    var T0r time.Time   //время запуска сервиса serv2om
    var T0 time.Time    //время запуска om310
	var Rpwh0, Rpwh, Rfrq []float64 // потребление по фазам и частота тока
	var Tsm string = ""//дата время" // T0 в формате дата время
	//имена параметров с их границами согласно документации на ОМ310
	var Parnb = []Pnb {{"tPt",0,1}, {"tnt",20,800}, {"ind",5,700}, {"Pnn",3,450}, {"rPn",0,2},
			 {"P1F",50,150}, {"P2F",30,100}, {"t1n",0,300}, {"t1F",1,60}, {"t2n",0,300},
			 {"t2F",1,60}, {"P2n",0,0}, {"rrS",0,4}, {"r2r",0,2}, {"t12",0,300},
			 {"Prn",3,450}, {"i^P",0,5}, {"i^S",1,40}, {"i^t",1,660}, {"i^r",0,2},
			 {"i_S",3,5}, {"i_t",1,2}, {"i_r",0,2}, {"U_S",270,415}, {"U_t",5,30},
			 {"U_r",0,2}, {"U^S",330,475}, {"U^t",1,10}, {"U^r",0,2}, {"UpS",15,120},
			 {"Upt",1,30}, {"Upr",0,2}, {"U<r",0,2}, {"Att",0,900}, {"Arr",0,1},
			 {"Apd",0,2}, {"Acd",0,3}, {"tSi",10,600}, {"Sin",0,1}, {"SiP",0,2},
			 {"SiC",0,1}, {"tbU",0,999}, {"LOC",0,9}, {"PAS",0,999}, {"PPP",0,1},
			 {"rSA",1,247}, {"rSS",0,1}, {"rSP",0,3}, {"rSO",0,120}, {"rPP",0,2},
			 {"rEL",14,14}, {"dUd",0,2}, {"dUc",0,4}, {"CCi",0,1}}
	// соответствующие заводские значения параметров ОМ310
	var Parv0 = []uint16 {0, 100, 10, 5, 0, 110, 90, 60, 5, 10,
			 5, 40, 0, 0, 5, 5, 0, 20, 100, 0, 
			 5, 10, 0, 0, 10, 0, 415, 2, 0, 35,
			 5, 0, 0, 5, 1, 1, 0, 60, 1, 1,
			 1, 0, 0, 123, 0, 1, 0, 0, 0, 1,
			 14, 1, 0, 0 }
	// Расшифровки основных параметров
	var ksd = map[string]string {"Pnn": "Номинальная мощность (квт)", "rPn": "Вариант расчёта порогов ==1",
				"P1F": "Основной порог %", "P2F": "Дополнительный порог %",
				"t1n": "Время до отключения реле основной нагрузки (sec)",
				"t1F": "Длительность отключенного состояния реле нагрузки (мин)",
				"t2n": "Время до отключения реле дополнительной нагрузки (сек)",
				"t2F": "Длительность отключенного состояния реле доп. нагрузки (мин)",
				"P2n": "Дополнительный порог включения реле (доп. нагрузки) %",
				"rrS": "Режим работы реле доп. нагрузки ==2 (включает доп. нагрузку)",
				"r2r": "Режим включения реле доп. нагрузки ==0 (через время t2F)",
				"t12": "Задержка включения доп. реле относительно включения реле нагрузки (сек)",
				"i^S": "Максимальный ток в режиме защиты по максимальным токам (А)",
				"i^t": "Задержка срабатывания защиты по максимальным токам (сек)",
				"i^r": "Разрешение работы защиты по максимальным токам =1 (без АПВ)" }
	//Коды аварий
	var Cerrnam = map[uint16]string {0:"AP^-Превышение основного порога",
			1:"APd-Превышение дополнительного порога",
			2:"Ai^Превышение максимального тока фазы",
			3:"Ai0-Превышение максимального тока нулевой последовательности",
			4:"ACo-Авария контактора",
			5:"AU<r-Нарушение порядка чередования фаз",
			6:"AU_-Линейное напряжение ниже минимально разрешённого",
			7:"AU^-Линейное напряжение выше максимально разрешённого",
			8:"AUp-Превышение максимума напряжения перекоса фаз",
			9:"Adu-Авария канала дистанционного управления",
			10:"EAd-Аварийное отключение нагрузки без возможности повторного включения",
			11:"EOd-Аварийное отключение нагрузки ",
			12:"Edc-Аварийное отключение нагрузки дистанционным выключателем",
			13:"EEP-Разрушение EEPROM (программируемые параметры повреждены)",
			40:"Код после установки заводских параметров"}
//Печать параметров, отличающихся от заводских
func Prpar(par []uint16) {
	for i, x:= range Parv0 {
		if x != par[i] {
	fmt.Printf("Параметр %s Адрес %d Значение [заводское %d] %d \n", Parnb[i].Pn, i+150, x, par[i])
		}
	}
}
//Печать заданных параметров (с адресами в срезе as) 
func Prpars(par []uint16, as []uint16) {
	for _, x := range as {
	i := x - 150
	kn := Parnb[i].Pn
	fmt.Printf("[%d] %s %s = %d \n", x, ksd[kn], kn, par[i])
	}
}		 
// получение измеряемых значений из ОМ310 и формирование выходных данных мониторинга
func (p *Sdfom) Valfrom310(conn net.Conn) {
	var er error
	var st, si, sU, sP  string //строки для вывода данных (время, ток, напряжение, мощность)  
//-- Измеряемые величины ОМ310
	var iF, iS, iN, iF0, ioP mbus.Dfom  // фазные токи, средние, максимальные (по фазам), нулевой и обратной последовательности 
	var UF, UL, UpP, UoP, UnP mbus.Dfom // фазные и линейные напряжения, прямая, обратная и нулевая поледоватеоьность
	var Pot, PoA, PoJ, PA, PC mbus.Dfom // мощности полная, активная, реактивная, активная по фазам, косинус фи по фазам
	var Frq mbus.Dfom //частота тока
	var Twrk, Pwh mbus.Dfom //время работы ОМ310 и активная электроэнергия по фазам
//--
	er = iF.Gettcp(100, 3, conn, 1) // читаем токи по фазам
	if er != nil {
		fmt.Println(er)
		os.Exit(1)
	}
	drmaxmin(0,0,iF)
	//---- перевод в нормальные единицы  и чтение остальных измерений  
	riF := Rint16(Rp.Dr[0][0][:3], Fdiup[0][0]) //токи по фазам
	er = iS.Gettcp(104, 3, conn, 1) //средний ток по фазам
	drmaxmin(0, 1, iS)
	riS := Rint16(Rp.Dr[0][1][:3], Fdiup[0][1])
	er = iN.Gettcp(107, 3, conn, 1) //максимальный ток по фазам
	drmaxmin(0, 2, iN)
	riN := Rint16(Rp.Dr[0][2][:3], Fdiup[0][2])
	er = iF0.Gettcp(103, 1, conn, 1) // ток нулевой последовательности
	drmaxmin(0 , 3, iF0)
	riF0 := Rint16(Rp.Dr[0][3][0:1], Fdiup[0][3])
	er = ioP.Gettcp(110, 1, conn, 1) // ток обратной поледовательности (перекос)
	drmaxmin(0, 4, ioP)
	rioP := Rint16(Rp.Dr[0][4][0:1], Fdiup[0][4])
	er = UF.Gettcp(111, 3, conn, 1) // фазные напряжения
	drmaxmin(1, 0, UF)
	er = UL.Gettcp(114, 3, conn, 1) // линейные
	drmaxmin(1, 1, UL)
	er = UpP.Gettcp(117, 1, conn, 1) // прямая последовательность
	drmaxmin(1, 2, UpP) 
	er = UoP.Gettcp(118, 1, conn, 1) // обратная последовательность (перекос)
	drmaxmin(1, 3, UoP)
	er = UnP.Gettcp(119, 1, conn, 1) // нулевая последовательность
	drmaxmin(1, 4, UnP)
	er = PA.Gettcp(126, 6, conn, 1) // активная мощность по фазам
	drmaxmin(2, 0, u21(PA))
	rPA := Rint16(Rp.Dr[2][0][:3], Fdiup[2][0])
	er = PoA.Gettcp(122, 2, conn, 1)  // полная активная мощность
	drmaxmin(2, 1, u21(PoA))
    rPoA := Rint16(Rp.Dr[2][1][0:1], Fdiup[2][1])
	er = PoJ.Gettcp(124, 2, conn, 1) // полная реактивная мощность
	drmaxmin(2, 2, u21(PoJ))
    rPoJ := Rint16(Rp.Dr[2][2][0:1], Fdiup[2][2]) 
	er = Pot.Gettcp(120, 2, conn, 1) // полная  мощность
	drmaxmin(2, 3, u21(Pot))
    rPot := Rint16(Rp.Dr[2][3][0:1], Fdiup[2][3])  
	er = PC.Gettcp(132, 3, conn, 1) // косинус фи по фазам
	drmaxmin(2, 4, PC)
    rPC := Rint16(Rp.Dr[2][4][:3], Fdiup[2][4])
    er = Pwh.Gettcp(90, 6, conn, 1) // электроэнергия (активная) по фазам
	rPwh := Rint32(Pwh, 0.1, 6)
    er = Frq.Gettcp(138, 1, conn, 1)
    rFrq := Rint16(Frq[0:1], 0.1) 
    er = Twrk.Gettcp(191, 1, conn, 1)
    rPwht := make([]float64,1)
    rPwht[0] = rPwh[0] + rPwh[1] + rPwh[2]
    st = fmt.Sprintf ("%s\n",time.Now().Round(time.Second).Format("2006-Jan-02 15:04:05"))
	si = fmt.Sprintf ("iF%.1f iS%.1f iN%.1f iF0%.1f ioP%.1f\n", riF, riS, riN, riF0, rioP)
	//si = fmt.Sprintf ("iF%d iS%d iN%d iF0%d ioP%d\n", iF, iS, iN, iF0, ioP)
	sU = fmt.Sprintf ("UF%d UL%d UpP%d UnP%d UoP%d\n", UF, UL, UpP, UnP, UoP)
    //sP = fmt.Sprintf ("PA%.1f PoA%.1f PoJ%.1f Pot%.1f PC%.1f \n", PA, PoA, PoJ, Pot, PC)
	sP = fmt.Sprintf ("PA%.1f PoA%.1f PoJ%.1f Pot%.1f PC%.1f \n", rPA, rPoA, rPoJ, rPot, rPC)
    spwh := fmt.Sprintf ("Pw*h%.1f TPw*h%.1f FFF%.1f Twrk%d\n", rPwh, rPwht , rFrq, Twrk)
	//sP = fmt.Sprintf ("PA%d PoA%d PoJ%d Pot%d PC%d \n", Rp.Dr[2][0][0:], Rp.Dr[2][1][0:1], Rp.Dr[2][2][0:1], Rp.Dr[2][3][0:1], Rp.Dr[2][4][0:])
	ara := *p
	if len(ara) > 0 { *p = ara[:0] } //сброс в начало среза
	*p = append (*p, st)
	*p = append (*p, si)
	*p = append (*p, sU)
	*p = append (*p, sP)
    *p = append (*p, spwh)
}
func Rint16 (ix []uint16, fuct float64) (r []float64) {
	for _, x:= range ix {
	r = append (r, fuct*float64(x))
	}
	return r
}
func Rint32 (ix []uint16, fuct float64, n int) (r []float64) {
	for i := 0; i < n ; i++ { 
		x := int32(ix[i+1])
		x <<= 16
		x |= int32(ix[i])
		i++
		r = append (r, fuct*float64(x))
	}
	return r
}
func hformat(s string, x interface{}) string {
	str := "<tr><td>%s</td><td>"
	switch x.(type) {
	case string:
		str += "%s"
	case []uint16:
		str += "%d"
	case []float64:
		str += "%.1f"
	}
	str += "</td></tr>"
	return fmt.Sprintf(str, s, x)
}
// Формирование значения Rp.Dr ("сырой точки")
func drmaxmin(i int, j int, r mbus.Dfom) {
	for k, x := range r {
	Rp.Dr[i][j][k] = x //?
	   // if x > Max.D[i][j][k] {
		//Max.D[i][j][k] = x
		//Max.T[i][j][k] = Tn
		//}
	    //if x < Min.D[i][j][k] {
		//Min.D[i][j][k] = x
		//Min.T[i][j][k] = Tn
		//}
  	}
}

// Преобразование сырых значений 2uint16 в 1uint (только для мощностей) 
func u21(ix []uint16) (x16 []uint16) {
	for i, x := range ix {
	if (i & 1) == 1 { continue}
	x16 = append(x16, x)
	}
	return x16
}
//- формируем данные текущей точки tiup в строку
func (p *Sdfom) Vfromsrv(rp *Rpoint) {
    var frq [1]uint16
    var pwh [6]uint16
    var rfrq, rpwh []float64 //частота тока и энерго-потребление по фазам 
	var st, si, sU, sP, sfe  string //строки для вывода данных (время, ток, напряжение, мощность)  
	var riF, riS, riN, riF0, rioP []float64  // фазные токи, средние, максимальные (по фазам), нулевой и обратной последовательности 
	var rUF, rUL, rUpP, rUoP, rUnP []float64 // фазные и линейные напряжения, прямая, обратная и нулевая поледоватеоьность
	var rPot, rPoA, rPoJ, rPA, rPC []float64 // мощности полная, активная, реактивная, активная по фазам, косинус фи по фазам
    riF = datu(0, 0 , 3, rp)
    riS = datu(0, 1 , 3, rp)
    riN = datu(0, 2 , 3, rp)
    riF0 = datu(0, 3, 1, rp)
    rioP = datu(0, 4 , 1, rp)
	rUF = datu(1, 0 , 3, rp)
    rUL = datu(1, 1 , 3, rp)
    rUpP = datu(1, 2 , 1, rp)
    rUoP = datu(1, 3 , 1, rp) 
    rUnP = datu(1, 4 , 1, rp)
    rPA = datu(2, 0 , 3, rp)
	rPoA = datu(2, 1 , 1, rp) // полная активная мощность
	rPoJ = datu(2, 2 , 1, rp) // реактивная мощность
    rPot = datu(2, 3 , 1, rp) //полная мощность
	rPC = datu(2, 4 , 3, rp) //косинус фи по фазам
// добавляем частоту тока, и потребление электроэнергии
                frq[0] = (*rp).Dr[0][4][1] //частота тока rdat.Dr
                pwh[0], pwh[1] = (*rp).Dr[1][2][1], (*rp).Dr[1][2][2] //фаза А
                pwh[2], pwh[3] = (*rp).Dr[1][3][1], (*rp).Dr[1][3][2] //фаза В
                pwh[4], pwh[5] = (*rp).Dr[1][4][1], (*rp).Dr[1][4][2] //фаза с
                rpwh = Rint32(pwh[0:], 0.1, 6) 
		rfrq = Rint16(frq[0:], 0.1)
		rpwht := make([]float64, 1)
		rpwht[0] = rpwh[0] + rpwh[1] + rpwh[2] 
 // вывод результатов
    st = fmt.Sprintf ("%s]\n",T0r.Add(rp.Tr).Round(time.Second).Format("2006-01-02 15:04:05"))
	si = fmt.Sprintf ("iF%.1f iS%.1f iN%.1f iF0%.1f ioP%.1f\n", riF, riS, riN, riF0, rioP)
	//si = fmt.Sprintf ("iF%d iS%d iN%d iF0%d ioP%d\n", iF, iS, iN, iF0, ioP)
	sU = fmt.Sprintf ("UF%.0f UL%.0f UpP%.0f UnP%.0f UoP%.0f\n", rUF, rUL, rUpP, rUnP, rUoP)
	sP = fmt.Sprintf ("PA%.1f PoA%.1f PoJ%.1f Pot%.1f PC%.1f\n", rPA, rPoA, rPoJ, rPot, rPC)
    sfe = fmt.Sprintf("FFF%.1f PW*h%.1f tPW*h%.1f \n", rfrq, rpwh, rpwht)
	//sP = fmt.Sprintf ("PA%d PoA%d PoJ%d Pot%d PC%d\n", PA, PoA ,PoJ ,Pot ,PC)
	ara := *p
	if len(ara) > 0 { *p = ara[:0] } //сброс в начало среза
	*p = append (*p, st)
	*p = append (*p, si)
	*p = append (*p, sU)
	*p = append (*p, sP)
    *p = append (*p,sfe)
}
func datu(i ,j, nk int, rpa *Rpoint) []float64 {
    var rx []float64
    for k :=0; k < nk; k++ {
    xr := *rpa
    x := float64(xr.Dr[i][j][k]) * Fdiup[i][j]
    rx = append(rx, x)
    }
    return rx
}

