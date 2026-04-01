package main
import (
    "fmt"
    "net"   
	"os"
	"log"
	"bytes"
	"io"
	//"path/filepath"
	"time"
	"github.com/Mikhail-go/mbus"	
    "context"
    influxdb2 "github.com/influxdata/influxdb-client-go/v2"
     "github.com/influxdata/influxdb-client-go/v2/api/write"
)

var tnow time.Time  //время измерения точки iup на стороне сервера 
var rdat Rpoint //точка {iup,t} полученная с сервера
var conn net.Conn // сетевое соединение с сервером по tcp
var spwh [6]uint16 //pwh с сервера
var sfrq [1]uint16 //frq c сервера
var namr = [][]string {{"iF", "iS", "iN", //имена измеряемых значаний, как в документации
			"i0F", "ioF"},
			{"UF", "UL", "UpP", 
			"UoP", "U0p" },
			{"PA", "PoA", "PoJ",
			"Pot", "PC"}}
var fields = map[string]interface{} { //имена 1-фазных значений для influxdb2
        "iF": 0.,
        "iS":0.,
        "iN":0.,
        "UF":0.,
        "UL":0.,
        "PA":0.,
        "PC":0.,
        "Wh":0., //текущее потребление по фазам (электроэнергия)
}
var tfields = map[string]interface{} { //имена общих (3-х фазных) значений для influxdb2 
        "i0F":0.,
        "ioF":0.,
        "UpP":0.,
        "UoP":0.,
        "U0P":0.,
        "PoA":0.,
        "PoJ":0.,
        "Pot":0.,
        "FFF":0., //частота тока
        "Wht":0., //общее потребление (вычисляется как сумма фазных значений)
}
func main() {
   token :=""  //токен influxdb2
   url := "http://localhost"   //ip адрес, где база
   client := influxdb2.NewClient(url, token)
   org := "KP"
   bucket := "OM310"
    //bucket := "home"
   writeAPI := client.WriteAPIBlocking(org, bucket)
    tags := map[string]string{
		"1F": "A",
	}
    ttags := map[string]string{
		"3F": "OM",
	}
    var stags = []string {"A","B","C"}    //tags значения для фаз A,B,C 
	var ticker *time.Ticker //
	var bufd bytes.Buffer //буфер строки записи на диск
    var t0ru mbus.Dfom
    var poolrun, tlmr, lshr, tics mbus.Dfom //флаг опроса ОМ310, интервал просмотра (мин), сдвиг просмотра(часы), интервал опроса ом (сек)
	var rcs, rss, rerr1, rerr2 mbus.Dfom //регистры команд,состояния и регистры ошибок ОМ310
	var jerr = [5]mbus.Dfom {{40,10000,76,19264}, {40,10000,76,19264}, {40,10000,76,19264}, {40,10000,76,19264}, {40,10000,76,19264}} // журнал аварий с начальными установками OM310
	var frq, pwh mbus.Dfom //частота тока, потребление по фазам
	var twrk mbus.Dfom //время включенного состояния ОМ310	
	omp := make([]uint16, 55) // внутренние параметры ОМ310 
	var p1 = mbus.Dfom {0} // параметры читаем по одному
	var bpars bytes.Buffer // формирователь буфера строки параметров
	var parfile, txtfile  *os.File // дескрипторы для записи параметров и данных измерений на диск
	var vs Sdfom
	hwrk, tpwname, err := filnamFromCommand() //получаем входные параметры из командной строки
	//if err != nil {
	//	fmt.Println(err)
	//	os.Exit(1)
	//}
    fmt.Printf ( " Файл мониторинга:%s время до завершения (часы): %d\n", tpwname, hwrk)
	ipport := ":4545"
    	conn, err = net.Dial("tcp", ipport) 
    	if err != nil { 
        fmt.Println(err) 
        return
    	}
    	defer conn.Close()
    err = t0ru.Gettcp(1, 4 , conn, 0) // получение текущего временного интервала от старта сервера
    if err != nil {
    fmt.Println ("Ошибка обмена с сервером serv2om")
    return
    }
    err = poolrun.Gettcp(2, 1 , conn, 0) // флаг опроса
    err = tlmr.Gettcp(3, 1 , conn, 0) // интервал просмотра
    err = lshr.Gettcp(4, 1, conn, 0) // сдвиг просмотра
    err = tics.Gettcp(5, 1, conn, 0) // интервал опроса
    dtfs := drget(t0ru) // прошло времени от старта сервера
   // fmt.Println("Прошло времени от старта программы serv2om: ", dtfs)
    T0r = time.Now().Add(-dtfs)  //нулевая точка отсчёта времени здесь
    fmt.Printf (" Опрос (флаг, интервал): [%v %v], просмотр (сдвиг, интервал) : [%v %v]\n", poolrun[0], tics[0], lshr[0], tlmr[0])
	err = rss.Gettcp(240, 1, conn, 1)  //прочитали регистр состояния прямо из Ома
	if err != nil {
	fmt.Println(err)
	return
	}
    //--канал данных с клавиатуры
    ccmd := make(chan string)
	done := make(chan bool)
	var scmd string
		go func() {
	for {
		scmd = ""
		fmt.Scanln(&scmd)
		ccmd<- scmd
	}
	}()
    //--
    err = pwh.Gettcp(90, 6, conn, 1) // электроэнергия (активная) по фазам напрямую из Ом310
	Rpwh0 = Rint32(pwh, 0.1, 6)
	Rpwh = Rint32(pwh, 0.1, 6)
	fmt.Printf("Регистр состояния %x\n Электроэнергия по фазам %.1f квт*час\n", rss, Rpwh0)
	if parfile, err = os.Create("PL310config.txt"); err != nil {
			log.Fatal(err)
		}
    _ = pause("Пауза - нажмите Enter", ccmd)
	fnametxt := tpwname
	//fnametxt += ".txt"
	if txtfile, err = os.Create(fnametxt); err != nil {
			log.Fatal(err)
		}
	defer txtfile.Close()
	defer parfile.Close()
	wtxt := io.Writer(txtfile)
	wpar := io.Writer(parfile)
	bpars.Write([]byte("[PL310config]\n")) //первая строка в файле параметров
	fmt.Println(" Чтение настроек ОМ310...") //  
	for i:=uint16(0); i<53 ;i++ {
	ipar := 150+i
	err =  p1.Gettcp(ipar, 1, conn, 1) // читаем по одному 53 параметра
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	omp[i] = p1[0]
	fmt.Printf ("[%d:%d] ", ipar, omp[i])
	bpars.WriteString (fmt.Sprintf ("%d=%d\n", ipar, p1[0]))
	} 
	err = p1.Gettcp(239, 1, conn, 1)  //+ читаем паметр 239 (сброс счётчиков электроэнергии)
	omp[53] = p1[0]
	fmt.Printf ("[%d:%d]\n", 239, omp[53])
	bpars.WriteString (fmt.Sprintf ("%d=%d\n", 239, p1[0]))
	bpars.WriteTo(wpar) //запись буфера в файл
	Prpar(omp) //печать параметров, отличных от заводских
	_ = pause("Пауза - нажмите Enter", ccmd)
    // горутина контроля завершения этой программы
			go func() {
			time.Sleep(time.Duration(hwrk) * time.Hour)
			done <- true
			}()
	//-
	ticker = time.NewTicker(time.Duration(tics[0]) * time.Second)  // создание канала таймера тиков и запуск тикера
	defer ticker.Stop()
	legenda ()
  	for {
		select {
		    case <- done :
		        sfin := time.Now().Format("2006-Jan-02 15:04:05")
		        bufd.WriteString(sfin) // 
		        bufd.WriteTo (wtxt)	//пишем на диск	
		        return	//завершение работы

		//ожидания по каналам таймера и клавиатуры независимы !
		    case  <-ticker.C:    
                if poolrun[0] == 0 { break}  // опрос выключен  
                err := getdat(conn) //прочитали точку в rdat
                    if err != nil {
                    fmt. Println( " Нет данных от сервера")
                    return
                     }
                tnow = T0r.Add(rdat.Tr) // абсолютное время измерения текущей точки на стороне сервера serv2om 
                //deb fmt.Println(tnow)       
        // добавляем частоту тока, и потребление электроэнергии
                sfrq[0] = rdat.Dr[1][4][1] //частота тока
                spwh[0], spwh[1] = rdat.Dr[2][1][1], rdat.Dr[2][1][2] //фаза А
                spwh[2], spwh[3] = rdat.Dr[2][2][1], rdat.Dr[2][2][2] //фаза В
                spwh[4], spwh[5] = rdat.Dr[2][3][1], rdat.Dr[2][3][2] //фаза с
                Rpwh = Rint32(spwh[0:], 0.1, 6) 
			    Rfrq = Rint16(sfrq[0:], 0.1)
        //- работаем с базой
                tfields["FFF"] = Rfrq[0]    //частота тока
                tfields["Wht"] = Rpwh[0] + Rpwh[1] + Rpwh[2] //полная электроэнергия
                for k, tg := range stags {  //цикл по фазам А, В и С
                tags["1F"] = tg
                fieldsval(k)
                fields["Wh"] = Rpwh[k]
                point := write.NewPoint("om310_tst", tags, fields, tnow)   // формируем point с данными для выбранной фазы 
                err := writeAPI.WritePoint(context.Background(), point) // и пишем его в базу 
                    if err != nil {
        		    fmt.Println("Ошибка записи в базу!")
                    break
	                }
                }
                point := write.NewPoint("om310_tst", ttags, tfields, tnow) //формируем point 3-фазных (общих) данных
                err = writeAPI.WritePoint(context.Background(), point)  //и пишем в базу
                if err != nil {
        		fmt.Println("Ошибка записи в базу")
                //break
	            }
    //- текстовые данные текущей точки
                vs.Vfromsrv(rdat)
				bufd.WriteString(fmt.Sprintf ("%s\n",vs)) //
                tpwh := make([]float64,1)
                tpwh[0] = Rpwh[0] + Rpwh[1] + Rpwh[2]
                bufd.WriteString(fmt.Sprintf ("Pw*h%.1f TPw*h%.1f FFF%.1f\n", Rpwh , tpwh, Rfrq))
				bufd.WriteTo (wtxt)	//пишем на диск	
	//ждём ввода строки с клавиатуры через канал ccmd	
		    case cm := <-ccmd :
			    var c byte
			        if len(cm) >0 {
				    bcm := []byte(cm)
				    c = bcm[0]
			        }
			if c == 0 {c = 'v'} //чтобы данные выводились сразу по нажатию Enter
	        // разбирам команды с клавиатуры (один символ)
			    switch c { 
			        case 'q' :	//завершение
			        return
    //--------------------------------------------------------------------------------
                case 'r' :
                        scp := fmt.Sprintf("Флаг опроса: = %d, диапазон [%d:%d],новое значение?", poolrun[0], 0, 1)
                        x, erx := getnm (scp, ccmd, poolrun[0], 0, 1)
                             if erx != nil {
                            //fmt.Println(erx) //ввели не то
                            break 
                    }
                    poolrun[0] = uint16(x)
                    //fmt.Println(poolrun)
                    err = mbus.Puttcp(2, poolrun[0], conn, 0)
                    scp = fmt.Sprintf("Интервал просмотра (минуты): = %d, диапазон [%d:%d],новое значение?", tlmr[0], 10, 360 * 24)
                    x, erx = getnm (scp, ccmd, tlmr[0], 10, 360 * 24)
                        if erx != nil { break }
                    tlmr[0] = uint16(x)
                    //fmt.Println(tlmr)
                    err = mbus.Puttcp(3, tlmr[0], conn, 0)
                    scp = fmt.Sprintf("Сдвиг начала просмотра (часы): = %d, диапазон [%d:%d],новое значение?",  lshr[0], 0, 360 * 24 * 6)
                    x, erx = getnm (scp, ccmd, lshr[0], 0, 360 *24 *6)
                    if erx != nil { break }
                    lshr[0] = uint16(x)
                //fmt.Println(lshr)
                     err = mbus.Puttcp(4, lshr[0], conn, 0) 
                    legenda()   
		//-----------------------------------------------------------------------------
			    case 'l' :
			    err = rcs.Gettcp (220, 1, conn, 1)
			    err = rss.Gettcp(240, 1, conn, 1)
			    fmt.Printf("rcs=%x rss=%x\n", rcs, rss)
			        if (rss[0] & 2) == 2 {
			         fmt.Println("Реле нагрузки уже включено")
			        } else {
			            pause ("Всё готово к включению нагрузки - Enter", ccmd)
			            err = mbus.Puttcp (220, 1, conn, 1) //запись
			            fmt.Println("Выдана команда на включение реле нагрузки")
			            pause ("pause -Ждём 5 сек... ENTER",ccmd)
			            err = rcs.Gettcp (220, 1, conn, 1)
			            err = rss.Gettcp (240, 1, conn, 1)
			            fmt.Printf("rcs=%x rss=%x\n", rcs, rss)
                        if (rss[0] & 2) == 2 {fmt.Println ("Реле включено")}
                        }
			       // if (rss[0] & 2) == 2 {fmt.Println ("Нагрузка включена")}
                legenda()
		//-------------------------------------------------------------------------------
			case 'z' :
			    err = rcs.Gettcp (220, 1, conn, 1)
			    err = rss.Gettcp (240, 1, conn, 1)
			    fmt.Printf("rcs=%x rss=%x\n", rcs, rss)
			        if (rss[0] & 2) == 0 {
			         fmt.Println("Реле нагрузки уже выключено")
			        } else {
			        pause ("Всё готово к отключению нагрузки - Enter", ccmd)
			        err = mbus.Puttcp(220, 0, conn, 1) //запись 0 (отключение реле нагрузки)
			        pause ("Выдана команда на отключение нагрузки- Enter", ccmd)
			        err = rcs.Gettcp (220, 1, conn, 1)
			        err = rss.Gettcp (240, 1, conn, 1)
			        fmt.Printf("rcs=%x rss=%x\n", rcs, rss)
                    if (rss[0] & 2) == 0 { fmt.Println("Реле нагрузки выключено") }
                    }
                legenda()
		//-------------------------------------------------------------------------------------------------
		    case 'p' :
                poolrun[0] = 0
                err = mbus.Puttcp(2, poolrun[0], conn, 0) //на всякий случай выключаем на сервере автомата опроса чтобы не мешал 
			    a, err := getn ("Адрес параметра?:", ccmd)
			       if (err != nil) {
			                fmt.Println(" Ошибка ввода ")
                             legenda()
                        break
			       } else { 
			            if (a < 152 || a > 202) {
                                                fmt.Println(" Адрес должен быть числом от 152 до 202")
                                                legenda()
                                                break
                                                }
			            if (a > 190 && a < 201) {
                                                fmt.Println("Изменение параметров с адресами со 191 до 200 запрещено!") 
			                                    legenda()
                                                break
                                                }
			        ia := a - 150 //индекс параметра
			        pnam := Parnb[ia].Pn //имя изменяемого параметра
			        err = p1.Gettcp(a, 1, conn, 1) //считываем текущее значение изменяемого параметра
	                scp := fmt.Sprintf("Параметр %s = %d, диапазон [%d:%d],новое значение?", pnam, p1[0], Parnb[ia].Pl, Parnb[ia].Ph)
			        v, err := getn (scp, ccmd)
				        if err !=nil {
				        fmt.Println(" Ошибка ввода")
                        legenda()
				        break
				        }
			            if p1[0] == v {
                        fmt.Println ("На то же значение не меняем!")
                        legenda()
                        break
                        }
			            if v < Parnb[ia].Pl || v > Parnb[ia].Ph {
			            fmt.Printf("Вне допустимого диапазона [%d:%d] \n",Parnb[ia].Pl, Parnb[ia].Ph)
				        } else {
			                fmt.Printf("Адрес [%d] параметр %s: меняем %d на  %d\n", a, pnam, p1[0], v) 
			                yn := byte('y')
			                    if pause("Уверены [y/n]?", ccmd) != yn {
                                legenda()
                                break
                                }
		                    err = mbus.Puttcp(a, v, conn, 1)
		    	              if err != nil {
                               fmt.Println("Ошибка записи параметра в ОМ310 !")
                              legenda()
                              break
                              }
                            omp[a-150] = v
			                fmt.Printf("Успешное обновление параметра %s выполнено \n", pnam)
			            } //
			        legenda()
                    }
            poolrun[0] = 1
            err = mbus.Puttcp(2, poolrun[0], conn, 0) //снова включаем на сервере автомата опроса ом
		//----------------------------------------------------------------------------		
			case 'c' :
			err = mbus.Puttcp(239, 1 , conn, 1) //команда записи 1 в рег. 239 (сброс счётчиков электроэнергии)
			if err != nil {
			fmt.Println("Ошибка записи параметра в ОМ310")
			} else {
			    fmt.Println("Выполнен сброс счётчиков электроэнергии")
                }
            legenda()
		//------------------------------------------------------------------------------------------------
			case 'x' :  //регистры и журнал ошибок
			    err = rss.Gettcp(240, 1, conn, 1)
			    err = rerr1.Gettcp(241, 1, conn, 1)
			    err = rerr2.Gettcp(242, 1, conn, 1)
			    fmt.Printf ("Регистр состояния и регистры ошибок(hex):%x %x %x\n", rss, rerr1, rerr2)
			    omstprn(conn)
			    err = frq.Gettcp(138, 1, conn, 1) // частота тока
			    rfrq := Rint16(frq, 0.1)
			    err = pwh.Gettcp(90, 6, conn, 1) // электроэнергия (активная) по фазам
			    rpwh := Rint32(pwh, 0.1, 6)
			    err = twrk.Gettcp(191, 1, conn, 1) // время работы ОМ310с момента включения (ч)
	            fmt.Printf ("Потребление (квт*час)%.1f Частота тока (гц)%.1f \n Полное время работы Ома (часы)%d\n",rpwh, rfrq, twrk)
			    fmt.Println("	Журнал аварий:")
			    for i:= uint16(0) ; i<5 ; i++ {
			        k := i*4			
			        err = jerr[i].Gettcp(243+k, 4, conn, 1)
			        nc := jerr[i][0]	//код аварии
			        v := jerr[i][1] //значение
			        t := int32(jerr[i][2])
			        t <<= 16
			        t = t + int32(jerr[i][3]) //время
			        rv := float64(v)
			        if nc < 2 { rv = 0.1*rv}
	                fmt.Printf ("[%d]:%s значение =%.1f время срабатывания %d (мин от вкл.)\n", nc, Cerrnam[nc], rv, t)			
			     }
            _ = pause("Пауза - нажмите Enter", ccmd)
            legenda()
		//--------------------------------------------------------------------------------------------------
			case 'o' :
			    var as = []uint16 {153,154,155,156,157,158,159,160,161,162,163,164,167,169,186,199,201}
			    Prpars(omp,as) //печать параметров из as среза
                _ = pause("Пауза - нажмите Enter", ccmd)
            legenda()
		//----------------------------------------------------------------------------------
			case 'a' :
			    for i:=0; i < 54; i++ {
			        ap := uint16(i+150)
			        err =  p1.Gettcp(ap, 1, conn, 1) // читаем по одному 53 параметра
			        fmt.Printf("[%d] %s = %d \n", ap, Parnb[i].Pn, p1)
			        b := pause("Пауза - нажмите Enter", ccmd)
			            if b != 0 {break}
			    }
			legenda()
		//-----------------------------------------------------------------------------------
			case 'v' :	//
			    vs.Valfrom310(conn)
			    fmt.Println (vs)
                break //
		//--------------------------------------------------------------------------------------
			case 'm' :   //
			    for i :=0; i <3; i++ {
			        for j :=0; j <5; j++ {
fmt.Printf("%s max %.1f:%s\n   min %.1f:%s\n", namr[i][j], vfs(i,j, Max.D[i][j]), bsdsec(Max.T[i][j]), vfs(i,j,Min.D[i][j]), bsdsec(Min.T[i][j]))
			        }
			    }
			_ = pause("Пауза - нажмите Enter", ccmd)
            legenda()
		//---------------------------------------------------------------------------------------					
			default :
            fmt.Println ("Не верная команда!")
			legenda ()
	       } //закрываем switch
		}  //закрывам select
	}	//закрываем for

}
func filnamFromCommand() (hx int, outfilename string, err error) {
	//if len(os.Args) == 1 {
 //err = fmt.Errorf("Формат команды:%s [время работы (часы)][имя выходного файла]", filepath.Base(os.Args[0]))
//		return 0, "", err
//	}
	outfilename = "/dev/null" //имя выходного файла данных по умолчанию
	hx = 240 // время до штатного завершенмя работы (часы)
    if len(os.Args) ==1 { return hx, outfilename, nil}
	switch na := len(os.Args); na >1 {    
		case na == 2 :
			fmt.Sscanf(os.Args[1], "%v", &hx)
		case na == 3 :
		    fmt.Sscanf(os.Args[1], "%v", &hx)
		    outfilename = os.Args[2]
	}
	return hx, outfilename, nil
}
func pause(s string, ccmd chan string) byte {
	var b byte
	fmt.Printf("%s", s)
	scmd := <-ccmd
	bs := []byte(scmd)
	if len(bs) == 0 {
		b = 0
		return b
		}
	b = bs[0]
	return b
}
func getn(s string, ccmd chan string) (n uint16, err error) {
 	//var n uint16
	fmt.Printf("%s", s)
	scmd := <-ccmd
	//if scmd == "" {err = fmt.Errorf(scmd)}
	_, err = fmt.Sscanf(scmd, "%d", &n)
	return n, err 
}
func getnm(s string, ccmd chan string, x, min, max uint16) (n uint16, err error) {
 	//var n uint16
	fmt.Printf("%s", s)
	scmd := <-ccmd
    n = x
	if scmd == "" {return x, nil} 
	_, err = fmt.Sscanf(scmd, "%d", &n)
   if err == nil {
            if n < min || n > max {
            err = fmt.Errorf("%s\n","вне диапазона")
            }             
    }
    return n, err 
}
func legenda() {
	var s bytes.Buffer
	s.WriteString("Команды управления:\n")
	s.WriteString("a - просмотр всех параметров \n")
	s.WriteString("p - изменение значения внутреннего параметра ОМ310 по заданному адресу \n")
	s.WriteString("o - значения параметров ОМ310, отличающиеся от заводских \n")
	s.WriteString("c - сбросить счётчик электроэнергии в ОМ310 \n")
	s.WriteString("z - отключить нагрузку \n")
	s.WriteString("l - включить нагрузку \n")
	s.WriteString("x - содержимое регистров счётчика электроэнергии,состояния и регистра команд \n")	
	s.WriteString("v - измеренные значения (токи , напряжения, мощности) \n")
	s.WriteString("m - максимумы и минимумы измерений за всё время мониторинга \n")
    s.WriteString("r - изменение параметров мониторинга на стороне сервера (serv2om) \n")
  	s.WriteString("q - выход \n")
	fmt.Printf ("%s",s.String())
}
func omstprn(conn net.Conn) {
	var rs mbus.Dfom
	var en = []string {"ЕСТЬ","НЕТ"}
	_ = rs.Gettcp(240, 1, conn, 1)
	s := en[1]
	if (rs[0] & 1) ==1  {s = en[0]}
	fmt.Printf("Наличие аварии :%s \n", s)
	s = en[1]
	if (rs[0] & 2) == 2 {s = en[0]}
	fmt.Printf("Включение реле нагрузки :%s \n", s)
	s = en[1]
	if (rs[0] & 4) == 4 {s = en[0]}
	fmt.Printf("Включение реле дополнительной нагрузки :%s \n", s)
}
func vfs(i int, j int, xs mbus.Dfom) []float64 {
	var rs []float64
	for _, x := range(xs) {
	r := float64(x) * Fdiup[i][j] // /float64(diup[i][j])     // 
	rs = append(rs, r)
	}
	return rs 
}
func bsdsec (t []time.Duration) string {
	var s bytes.Buffer
	s.WriteString("[")
	for _, x := range(t) {
    sx := fmt.Sprintf("%s ", T0r.Add(x).Format("15:04:05"))
	s.WriteString(sx)
	}
	s.WriteString("]")
	return s.String()
}
func sumf(rf []float64) []float64 {
	s := make([]float64, 1) 
	s[0] = rf[0] + rf[1] + rf[2]
	return s
}
func fieldsval(k int) {
        for i:=0; i<3;i++ {
                for j:=0; j<5;j++ {
                nv := len(Max.D[i][j][0:]) //nv= 1 (общие не фазные значания) или nv= 3 (значения по 3 фазам)
                if nv == 3 {fields[namr[i][j]] = float64(rdat.Dr[i][j][k]) * Fdiup[i][j]}
                if nv == 1 {tfields[namr[i][j]] = float64(rdat.Dr[i][j][0]) * Fdiup[i][j]}
                }
        }
}
func getdat(conn net.Conn) error {
    //var x uint16
    var ub mbus.Dfom 
    var err error   
    iu := 0
     err = ub.Gettcp(0, 49, conn, 0) //считываем 98 байт (последний Rdt )
        if err  != nil {
            return err
        }
  //deb   fmt.Println(ub)
        for i:= 0; i < 3; i++ {
            for j:=0; j <5; j++ {
                for k:=0; k <3 ; k++ {
                rdat.Dr[i][j][k] = ub[iu]    //        
                iu++            
                 }
            }
        }
        b := make([]byte,2)
        ib :=0
        for i, x := range(ub[iu:]) {
            if i > 0 {
            b = append(b,0)
            b = append(b,0)
            }
        b[ib] = byte(x)
        b[ib+1] = byte(x >>8)
        ib++
        ib++
        }
    rdat.Tr = time.Duration(b2int64(b[0:]))
    for i:= 0; i < 3; i++ {
            for j:=0; j <5; j++ {
                for k, max := range Max.D[i][j] {
                    x := rdat.Dr[i][j][k] 
                    if x > max {
                     Max.D[i][j][k] = x
                     Max.T[i][j][k] = rdat.Tr
                    }
                    min := Min.D[i][j][k]
                    if x < min {
                     Min.D[i][j][k] = x
                     Min.T[i][j][k] = rdat.Tr
                    }                   
                }
            }
     }
    return nil
}
func b2int64(b []byte) uint64 {
	var xl, xh uint
	xl = uint(b[1]) <<8  + uint(b[0])
	xh = uint(b[3]) <<8  + uint(b[2])
	xul := xh <<16 + xl
	xl = uint(b[5]) <<8  + uint(b[4])
	xh = uint(b[7]) <<8  + uint(b[6])
	xuh := xh <<16 + xl
	x := uint64(xuh) <<32 + uint64(xul) 
	return x
}
func rtget(t mbus.Dfom) (tx time.Time) {
    var str bytes.Buffer 
    var ib byte
    b := make([]byte,2)
    for i, x := range t {
        if i >0 {
        b = append(b,0)
        b = append(b,0)
        }
    b[ib] = byte(x)
    b[ib+1] = byte(x>>8)
    ib++
    ib++
    }
    for _, x := range (b) {
        if x == 0 {continue }   //отбрасываем 0-й хвост
    str.WriteString(string(x))
    }
    tx, _ = time.Parse("2006-01-02 15:04:05", str.String())
    return tx
}
func drget(x mbus.Dfom)  time.Duration {
    var u32 [2]uint32
    var u64 uint64
    u32[0] = uint32(x[0]) | uint32(x[1]) <<16
    u32[1] = uint32(x[2]) | uint32(x[3]) <<16
    u64 = uint64(u32[0]) | uint64(u32[1]) <<32
    return time.Duration(u64)
}
    
