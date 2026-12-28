package docs

// @title Currency Wallet API
// @version 1.0.0
// @description Войдите через /api/v1/login. В Authorize введите Bearer и значение поля token через пробел.
// @description Максимальный размер тела запроса — 1 МиБ.
// @BasePath /
// @accept json
// @produce json
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Формат — Bearer <JWT>.

// @Summary Зарегистрировать пользователя
// @Tags Пользователи
// @Param request body models.RegisterRequest true "Зарегистрировать пользователя"
// @Success 201 {object} models.MessageResponse
// @Failure 400 {object} errorcustom.CustomError "Некорректные данные или имя пользователя либо почта уже заняты"
// @Failure 500 {object} errorcustom.CustomError "Внутренняя ошибка"
// @Failure 503 {object} errorcustom.CustomError "Курсы недоступны"
// @Failure 504 {object} errorcustom.CustomError "Истекло время ожидания курсов"
// @Router /api/v1/register [post]

// @Summary Войти по имени и паролю
// @Tags Пользователи
// @Param request body models.LoginRequest true "Войти по имени и паролю"
// @Success 200 {object} models.TokenPair
// @Header 200 {string} Cache-Control "no-store"
// @Failure 400 {object} errorcustom.CustomError "Некорректный запрос"
// @Failure 401 {object} errorcustom.CustomError "Неверное имя пользователя или пароль"
// @Failure 500 {object} errorcustom.CustomError "Внутренняя ошибка"
// @Router /api/v1/login [post]

// @Summary Обновить пару токенов
// @Tags Пользователи
// @Description Сохраните оба новых токена. Прежний refresh_token больше не действует.
// @Param request body models.RefreshRequest true "Обновить пару токенов"
// @Success 200 {object} models.TokenPair
// @Header 200 {string} Cache-Control "no-store"
// @Failure 400 {object} errorcustom.CustomError "Некорректный запрос"
// @Failure 401 {object} errorcustom.CustomError "Недействительный refresh_token"
// @Failure 500 {object} errorcustom.CustomError "Внутренняя ошибка"
// @Router /api/v1/refresh [post]

// @Summary Получить остатки по валютам
// @Tags Кошельки
// @Security BearerAuth
// @Success 200 {object} models.BalanceResponse
// @Failure 401 {object} errorcustom.CustomError "Требуется действующий JWT"
// @Failure 500 {object} errorcustom.CustomError "Внутренняя ошибка"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Router /api/v1/balance [get]

// @Summary Проверить доступность баланса без тела ответа
// @Tags Кошельки
// @Success 200 "Запрос выполнен"
// @Security BearerAuth
// @Failure 401 "Требуется действующий JWT"
// @Failure 500 "Внутренняя ошибка"
// @Router /api/v1/balance [head]

// @Summary Получить курсы валют
// @Tags Кошельки
// @Description Курс показывает количество единиц валюты за один доллар США.
// @Security BearerAuth
// @Success 200 {object} models.RatesResponse
// @Failure 401 {object} errorcustom.CustomError "Требуется действующий JWT"
// @Failure 500 {object} errorcustom.CustomError "Failed to retrieve exchange rates"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Router /api/v1/exchange/rates [get]

// @Summary Проверить доступность курсов без тела ответа
// @Tags Кошельки
// @Success 200 "Запрос выполнен"
// @Security BearerAuth
// @Failure 401 "Требуется действующий JWT"
// @Failure 500 "Failed to retrieve exchange rates"
// @Router /api/v1/exchange/rates [head]

// @Summary Пополнить кошелёк
// @Tags Кошельки
// @Description Сумма округляется вниз до двух знаков. Отсутствующий кошелёк создаётся.
// @Security BearerAuth
// @Param request body models.WalletRequest true "Пополнить кошелёк"
// @Success 200 {object} models.WalletResponse
// @Failure 400 {object} errorcustom.CustomError "Invalid amount or currency"
// @Failure 401 {object} errorcustom.CustomError "Требуется действующий JWT"
// @Failure 404 {object} errorcustom.CustomError "Пользователь не найден"
// @Failure 500 {object} errorcustom.CustomError "Внутренняя ошибка"
// @Failure 503 {object} errorcustom.CustomError "Курсы недоступны"
// @Failure 504 {object} errorcustom.CustomError "Истекло время ожидания курсов"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Router /api/v1/wallet/deposit [post]

// @Summary Снять средства
// @Tags Кошельки
// @Description Сумма округляется вверх до двух знаков.
// @Security BearerAuth
// @Param request body models.WalletRequest true "Снять средства"
// @Success 200 {object} models.WalletResponse
// @Failure 400 {object} errorcustom.CustomError "Insufficient funds or invalid amount"
// @Failure 401 {object} errorcustom.CustomError "Требуется действующий JWT"
// @Failure 500 {object} errorcustom.CustomError "Внутренняя ошибка"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Router /api/v1/wallet/withdraw [post]

// @Summary Обменять валюту
// @Tags Кошельки
// @Description Валюты должны различаться. Входная сумма усекается до двух знаков. Зачисление округляется вниз, затем списание пересчитывается по фактическому зачислению и округляется вверх.
// @Security BearerAuth
// @Param request body models.ExchangeRequest true "Обменять валюту"
// @Success 200 {object} models.WalletResponse
// @Failure 400 {object} errorcustom.CustomError "Insufficient funds or invalid currencies"
// @Failure 401 {object} errorcustom.CustomError "Требуется действующий JWT"
// @Failure 500 {object} errorcustom.CustomError "Внутренняя ошибка"
// @Failure 503 {object} errorcustom.CustomError "Курсы недоступны"
// @Failure 504 {object} errorcustom.CustomError "Истекло время ожидания курсов"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Router /api/v1/exchange [post]

// @Summary Проверить доступность HTTP-сервера
// @Tags Состояние
// @Success 200 "Сервер отвечает"
// @Router /ready [get]

// @Summary Проверить доступность сервера без тела ответа
// @Tags Состояние
// @Success 200 "Запрос выполнен"
// @Router /ready [head]
