# Žaidimo reikalavimai
Šiame skyriuje pateikiami pagrindiniai kuriamo žaidimo funkciniai reikalavimai ir kiekvieno reikalavimo atitikimo kriterijai.

## 1.	Žaidimo funkciniai reikalavimai
1.	Keli žaidėjai - vienoje žaidimo partijoje gali žaisti bent 2 žaidėjai.
    - Visi žaidėjai vienu metu mato ir gali sąveikauti su bendra žaidimo aplinka.
2.	Žaidėjo judėjimas – žaidėjas gali judėti keturiomis kryptimis: aukštyn, dešinėn, žemyn, kairėn.
    - Žaidėjas negali pereiti per sienas ar žemėlapio ribas.
3.	Gyvybės - kiekvienas žaidėjas pradeda su 3 gyvybėmis.
    - Patekus į sprogimą prarandama gyvybė, o gyvybėms pasibaigus žaidėjas pašalinamas.
4.	Žemėlapis – žemėlapį sudaro laisvi langeliai, nepajudinamos sienos ir sunaikinami blokai.
    - Kiekvienos partijos metu sugeneruojamas tinkamas žemėlapis su laisvomis žaidėjų pradžios vietomis.
    - Nepajudinamos sienos
        - Žaidėjas negali pereiti per sieną.
        - Bomba nesunaikina sienos.
        - Sprogimas sustoja pasiekęs sieną.
    - Sunaikinami blokai
        - Žaidėjas negali pereiti per bloką.
        - Bomba gali sunaikinti bloką.
        - Sunaikintas blokas pašalinamas iš žemėlapio.
        - Sunaikinus bloką gali atsirasti bonusas.
5.	Bombos ir sprogimai – žaidėjas gali padėti bombą savo dabartinėje pozicijoje, jei nėra pasiekęs maksimalaus vienu metu aktyvių bombų skaičiaus. Po nustatyto laiko bomba sprogsta. Sprogimo zoną sudaro bombos langelis ir langeliai keturiomis kryptimis
    - Žaidėjas gali padėti bombą.
    - Bomba turi nustatytą sprogimo laiką.
    - Pasibaigus laikui bomba sprogsta.
    - Sprogimas sklinda keturiomis kryptimis.
    - Sprogimas negali pereiti per nejudamą sieną.
    - Sprogimas sunaikina sunaikinamus blokus.
    - Sprogimas pažeidžia sprogimo zonoje esančius žaidėjus.
    - Po sprogimo bomba pašalinama.
6.	Bonusai – sunaikinus blokus gali atsirasti bonusai, didinantys bombų skaičių, sprogimo nuotolį, greitį, arba gyvybių skaičių.
    - Bonusas gali atsirasti sunaikinus bloką.
    - Žaidėjas gali paimti bonusą.
    - Paimtas bonusas pašalinamas iš žemėlapio.
    - Bonusas pakeičia atitinkamą žaidėjo savybę.
7.	Susidūrimai – realizuojama žaidėjų, sienų, blokų, bombų, sprogimų ir bonusų susidūrimo logika.
    - Susidūrimai aptinkami automatiškai.
    - Susidūrimo rezultatas atnaujina bendrą žaidimo būseną.
    - Atnaujinta būsena perduodama visiems žaidėjams.
    - Kiekvienam objektų tipų deriniui pritaikoma atitinkama taisyklė:
        Susidūrimas | Rezultatas
        -|-
        Žaidėjas + Siena | Judėjimas neleidžiamas
        Žaidėjas + Blokas | Judėjimas neleidžiamas
        Žaidėjas + Bonusas | Bonusas paimamas
        Žaidėjas + Sprogimas | Prarandama gyvybė
        Sprogimas + Siena | Sprogimas sustoja
        Sprogimas + Blokas | Blokas sunaikinamas
        Žaidėjas + Žaidėjas | Judėjimas neleidžiamas
8.	Žaidimo pabaiga – laimi paskutinis likęs gyvas žaidėjas.
    - Sistema automatiškai nustato nugalėtoją ir parodo žaidimo pabaigą.
9.	Kliento-serverio komunikacija – žaidėjų veiksmai ir žaidimo būsena perduodami į ir iš serverio.
    - Serveris bus atsakingas už:
        - žaidimo kambario valdymą;
        - žaidėjų prisijungimą;
        - žaidėjų pozicijas;
        - žemėlapį;
        - bombas;
        - sprogimus;
        - susidūrimus;
        - gyvybių skaičiavimą;
        - pergalės sąlygos nustatymą;
        - bendros žaidimo būsenos sinchronizavimą.
    - Klientas bus atsakingas už:
        - vartotojo įvestį;
        - žaidėjo veiksmų siuntimą serveriui;
        - serverio siunčiamos būsenos gavimą;
        - žemėlapio atvaizdavimą;
        - žaidėjų atvaizdavimą;
        - bombų ir sprogimų atvaizdavimą.
    - Atitikimo kriterijai:
        - Klientas gali prisijungti prie serverio.
        - Serveris priima kelių klientų prisijungimus.
        - Klientas gali siųsti žaidėjo veiksmus serveriui.
        - Serveris apdoroja gautus veiksmus.
        - Serveris siunčia atnaujintą žaidimo būseną klientams.
        - Keli klientai mato vienodą žaidimo būseną.
